package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AsyncImageHandler struct {
	tasks             *service.ImageTaskService
	openAI            *OpenAIGatewayHandler
	execute           func(platform string, c *gin.Context)
	admission         *asyncImageAdmission
	completionTimeout time.Duration
	failureTimeout    time.Duration
}

// AsyncImageCapability is the small runtime snapshot consumed by the public
// capabilities endpoint.  Keep this separate from ImageTaskService so the
// route layer does not need to know how object-storage settings are resolved.
// Enabled controls admission of new tasks; Pollable controls whether existing
// task records can still be read after the feature is switched off.
type AsyncImageCapability struct {
	Enabled  bool
	Pollable bool
}

const (
	defaultImageTaskCompletionTimeout  = 2 * time.Minute
	defaultImageTaskFailureTimeout     = 15 * time.Second
	defaultAsyncImageMaxInflight       = 128
	defaultAsyncImageMaxInflightPerKey = 8
)

type asyncImageAdmission struct {
	mu          sync.Mutex
	slots       chan struct{}
	perKey      map[int64]int
	perKeyLimit int
}

func newAsyncImageAdmission(globalLimit, perKeyLimit int) *asyncImageAdmission {
	if globalLimit <= 0 {
		globalLimit = defaultAsyncImageMaxInflight
	}
	if perKeyLimit <= 0 || perKeyLimit > globalLimit {
		perKeyLimit = min(defaultAsyncImageMaxInflightPerKey, globalLimit)
	}
	return &asyncImageAdmission{
		slots: make(chan struct{}, globalLimit), perKey: make(map[int64]int), perKeyLimit: perKeyLimit,
	}
}

func (a *asyncImageAdmission) acquire(apiKeyID int64) (func(), bool) {
	if a == nil {
		return func() {}, true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.perKey[apiKeyID] >= a.perKeyLimit {
		return nil, false
	}
	select {
	case a.slots <- struct{}{}:
		a.perKey[apiKeyID]++
	default:
		return nil, false
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			<-a.slots
			if a.perKey[apiKeyID] <= 1 {
				delete(a.perKey, apiKeyID)
			} else {
				a.perKey[apiKeyID]--
			}
		})
	}, true
}

func NewAsyncImageHandler(tasks *service.ImageTaskService, openAI *OpenAIGatewayHandler) *AsyncImageHandler {
	globalLimit, perKeyLimit := defaultAsyncImageMaxInflight, defaultAsyncImageMaxInflightPerKey
	if openAI != nil && openAI.cfg != nil {
		globalLimit = openAI.cfg.ImageStorage.MaxInflightTasks
		perKeyLimit = openAI.cfg.ImageStorage.MaxInflightTasksPerAPIKey
	}
	h := &AsyncImageHandler{tasks: tasks, openAI: openAI, admission: newAsyncImageAdmission(globalLimit, perKeyLimit)}
	h.execute = h.executeWithGateway
	return h
}

// enabled reports whether the async image task feature is available. Object
// storage is the enablement gate: without it the endpoints are fully disabled
// so that large base64 results never land in Redis.
func (h *AsyncImageHandler) enabled() bool {
	return h != nil && h.tasks != nil && h.tasks.Enabled()
}

// pollable reports whether task lookups can be served. It is deliberately weaker
// than enabled(): results already written to Redis stay readable after the
// feature is switched off, so an in-flight task is never stranded.
func (h *AsyncImageHandler) pollable() bool {
	return h != nil && h.tasks != nil && h.tasks.Pollable()
}

// Capability returns a point-in-time view of the async image task runtime.
// Calling it is intentionally side-effect free from the handler's perspective;
// the injected storage resolver may refresh its own short-lived cache.
func (h *AsyncImageHandler) Capability() AsyncImageCapability {
	if h == nil {
		return AsyncImageCapability{}
	}
	return AsyncImageCapability{Enabled: h.enabled(), Pollable: h.pollable()}
}

// ImageResultDownloadLimit returns the effective result-image byte limit used
// by object-storage archiving. The route layer uses it to keep the public
// capability contract aligned with runtime validation instead of duplicating
// a stale constant.
func (h *AsyncImageHandler) ImageResultDownloadLimit(ctx context.Context) int64 {
	const defaultLimit int64 = 32 << 20
	if h == nil || h.openAI == nil {
		return defaultLimit
	}
	if h.openAI.imageStorageSettings != nil {
		return h.openAI.imageStorageSettings.MaxDownloadBytes(ctx)
	}
	if h.openAI.cfg != nil && h.openAI.cfg.ImageStorage.MaxDownloadByte > 0 {
		return h.openAI.cfg.ImageStorage.MaxDownloadByte
	}
	return defaultLimit
}

// Submit accepts the same payload as the synchronous Images endpoint and
// returns before the upstream image generation begins.
func (h *AsyncImageHandler) Submit(c *gin.Context) {
	if !h.enabled() {
		imageTaskJSONError(c, http.StatusNotFound, "not_found_error", "async image tasks are not enabled")
		return
	}
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || apiKey == nil || apiKey.UserID <= 0 || apiKey.ID <= 0 {
		imageTaskError(c, service.ErrImageTaskForbidden)
		return
	}
	platform := ""
	if apiKey.Group != nil {
		platform = apiKey.Group.Platform
	}
	// Composite groups are resolved to a concrete provider after the body is
	// read; every other platform is gated here exactly as before.
	composite := platform == service.PlatformComposite
	if !composite && !asyncImagePlatformSupported(platform) {
		imageTaskJSONError(c, http.StatusNotFound, "not_found_error", "Images API is not supported for this platform")
		return
	}
	if !service.GroupAllowsImageGeneration(apiKey.Group) {
		imageTaskJSONError(c, http.StatusForbidden, "permission_error", service.ImageGenerationPermissionMessage())
		return
	}
	if h == nil || h.tasks == nil || h.execute == nil {
		imageTaskError(c, service.ErrImageTaskUnavailable)
		return
	}

	body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		bodyLog := requestLogger(c, "handler.image_task.create")
		if handleRequestBodyReadError(c, bodyLog, err) {
			return
		}
		status, message := requestBodyReadFailure(bodyLog, c.Request, err)
		imageTaskJSONError(c, status, "invalid_request_error", message)
		return
	}
	if len(body) == 0 {
		imageTaskJSONError(c, http.StatusBadRequest, "invalid_request_error", "Request body is empty")
		return
	}
	if asyncImageRequestStreams(c.GetHeader("Content-Type"), body) {
		imageTaskJSONError(c, http.StatusBadRequest, "invalid_request_error", "streaming image requests cannot be submitted as asynchronous tasks")
		return
	}
	if composite {
		resolved, ok := resolveAsyncImageCompositePlatform(c, apiKey, body)
		if !ok {
			imageTaskJSONError(c, http.StatusBadRequest, "invalid_request_error", "Model is not supported by the Images API for composite groups")
			return
		}
		// From here on validation, audit, task metadata and execution all use the
		// concrete provider, matching the synchronous Images routes.
		platform = resolved
	}
	if err := h.validateRequest(c, platform, body); err != nil {
		imageTaskJSONError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	if !h.checkSecurityAuditBeforeSubmit(c, apiKey, platform, body) {
		return
	}
	releaseAdmission, admitted := h.admission.acquire(apiKey.ID)
	if !admitted {
		imageTaskJSONError(c, http.StatusTooManyRequests, "rate_limit_error", "too many asynchronous image tasks are already in progress")
		return
	}

	taskCtx, recorder, cancel, err := newAsyncImageContext(c, body, h.tasks.ExecutionTimeout())
	if err != nil {
		releaseAdmission()
		if !middleware2.RejectRequestBodyMemoryOverload(c, err) {
			imageTaskError(c, service.ErrImageTaskUnavailable)
		}
		return
	}
	task, err := h.tasks.Create(c.Request.Context(), service.ImageTaskOwner{UserID: apiKey.UserID, APIKeyID: apiKey.ID}, h.taskMetadata(c, platform, body))
	if err != nil {
		cancel()
		releaseAdmission()
		imageTaskError(c, err)
		return
	}

	pollURL := imageTaskPollURL(c.Request.URL.Path, task.ID)
	c.Header("Cache-Control", "no-store")
	c.Header("Location", pollURL)
	c.Header("Retry-After", "3")
	c.JSON(http.StatusAccepted, gin.H{
		"id":         task.ID,
		"task_id":    task.TaskID,
		"object":     task.Object,
		"status":     task.Status,
		"created_at": task.CreatedAt,
		"expires_at": task.ExpiresAt,
		"poll_url":   pollURL,
	})

	go h.run(task.ID, platform, taskCtx, recorder, func() {
		cancel()
		releaseAdmission()
	})
}

func asyncImagePlatformSupported(platform string) bool {
	return platform == service.PlatformOpenAI || platform == service.PlatformGrok
}

// resolveAsyncImageCompositePlatform returns the concrete provider a composite
// key's image request routes to. compositeTargetPlatformMiddleware has already
// applied explicit routes and built-in detection; the body model is only a
// fallback for requests that reached the handler without a route decision.
// Unresolved models and providers without an Images API are rejected.
func resolveAsyncImageCompositePlatform(c *gin.Context, apiKey *service.APIKey, body []byte) (string, bool) {
	model := requestmodel.FromBodyForRoute(c.FullPath(), c.GetHeader("Content-Type"), body)
	ensureCompositeTargetPlatform(c, apiKey, model)
	platform, ok := service.ResolvedTargetPlatformFromContext(c.Request.Context())
	if !ok || !asyncImagePlatformSupported(platform) {
		return "", false
	}
	return platform, true
}

func (h *AsyncImageHandler) checkSecurityAuditBeforeSubmit(c *gin.Context, apiKey *service.APIKey, platform string, body []byte) bool {
	if h == nil || h.openAI == nil {
		return true
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		imageTaskJSONError(c, http.StatusInternalServerError, "api_error", "User context not found")
		return false
	}
	model := ""
	moderationBody := body
	if platform == service.PlatformGrok {
		parsed := service.ParseGrokMediaRequest(c.GetHeader("Content-Type"), body)
		model, moderationBody = parsed.Model, parsed.ModerationBody()
	} else if h.openAI.gatewayService != nil {
		parsed, err := h.openAI.gatewayService.ParseOpenAIImagesRequest(c, body)
		if err != nil {
			imageTaskJSONError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
			return false
		}
		model, moderationBody = parsed.Model, parsed.ModerationBody()
	}
	if len(moderationBody) == 0 {
		c.Set(securityAuditCompletedContextKey, true)
		return true
	}
	reqLog := requestLogger(c, "handler.async_image.security_audit",
		zap.Int64("user_id", subject.UserID), zap.Int64("api_key_id", apiKey.ID), zap.String("model", model))
	decision := h.openAI.checkSecurityAudit(c, reqLog, apiKey, subject, service.ContentModerationProtocolOpenAIImages, model, moderationBody)
	if decision != nil && !decision.AllowNextStage {
		h.openAI.openAISecurityAuditError(c, decision)
		return false
	}
	return true
}

func (h *AsyncImageHandler) Get(c *gin.Context) {
	// Polling deliberately does not require the feature to be enabled, only that
	// the task store is reachable. Turning the switch off in the admin UI must not
	// strand tasks that were already accepted — their results are still in Redis
	// and their submitters are still polling.
	if !h.pollable() {
		imageTaskJSONError(c, http.StatusNotFound, "not_found_error", "async image tasks are not enabled")
		return
	}
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || apiKey == nil || apiKey.UserID <= 0 || apiKey.ID <= 0 {
		imageTaskError(c, service.ErrImageTaskForbidden)
		return
	}
	task, err := h.tasks.Get(c.Request.Context(), service.ImageTaskOwner{UserID: apiKey.UserID, APIKeyID: apiKey.ID}, c.Param("task_id"))
	if err != nil {
		imageTaskError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	if task.Status == service.ImageTaskStatusProcessing {
		c.Header("Retry-After", "3")
	}
	c.JSON(http.StatusOK, task)
}

func (h *AsyncImageHandler) validateRequest(c *gin.Context, platform string, body []byte) error {
	if h.openAI == nil || h.openAI.gatewayService == nil {
		return nil
	}
	if platform == service.PlatformGrok {
		parsed := service.ParseGrokMediaRequest(c.GetHeader("Content-Type"), body)
		if strings.TrimSpace(parsed.Model) == "" {
			return errors.New("model is required")
		}
		return nil
	}
	parsed, err := h.openAI.gatewayService.ParseOpenAIImagesRequest(c, body)
	if err != nil {
		return err
	}
	if parsed.Stream {
		return errors.New("streaming image requests cannot be submitted as asynchronous tasks")
	}
	return nil
}

func (h *AsyncImageHandler) taskMetadata(c *gin.Context, platform string, body []byte) service.ImageTaskMetadata {
	metadata := service.ImageTaskMetadata{
		Platform:  platform,
		Operation: "generation",
	}
	if strings.Contains(c.Request.URL.Path, "/images/edits") {
		metadata.Operation = "edit"
	}
	if platform == service.PlatformGrok {
		parsed := service.ParseGrokMediaRequest(c.GetHeader("Content-Type"), body)
		metadata.Model = parsed.Model
		metadata.ImageCount = parsed.N
		return metadata
	}
	if h.openAI != nil && h.openAI.gatewayService != nil {
		if parsed, err := h.openAI.gatewayService.ParseOpenAIImagesRequest(c, body); err == nil {
			metadata.Model = parsed.Model
			metadata.ImageCount = parsed.N
		}
	}
	return metadata
}

func (h *AsyncImageHandler) executeWithGateway(platform string, c *gin.Context) {
	if h.openAI == nil {
		imageTaskJSONError(c, http.StatusServiceUnavailable, "api_error", "image gateway is unavailable")
		return
	}
	if platform == service.PlatformGrok {
		h.openAI.GrokImages(c)
		return
	}
	h.openAI.Images(c)
}

func (h *AsyncImageHandler) run(taskID, platform string, taskCtx *gin.Context, recorder *httptest.ResponseRecorder, cancel context.CancelFunc) {
	defer cancel()
	defer func() {
		if recovered := recover(); recovered != nil {
			logger.L().Error("image_task.execution_panicked", zap.String("task_id", taskID), zap.Any("panic", recovered))
			h.failTask(taskID, http.StatusInternalServerError, imageTaskErrorPayload("api_error", "image generation task panicked"))
		}
	}()

	h.execute(platform, taskCtx)
	body := bytes.TrimSpace(recorder.Body.Bytes())
	if err := taskCtx.Request.Context().Err(); err != nil && len(body) == 0 {
		h.failTask(taskID, http.StatusGatewayTimeout, imageTaskErrorPayload("timeout_error", "image generation task timed out"))
		return
	}
	statusCode := recorder.Code
	if statusCode == 0 {
		statusCode = http.StatusOK
	}
	if statusCode >= http.StatusOK && statusCode < http.StatusMultipleChoices {
		if len(body) == 0 || !json.Valid(body) {
			h.failTask(taskID, http.StatusBadGateway, imageTaskErrorPayload("api_error", "upstream returned an invalid image response"))
			return
		}
		err := runBoundedImageTaskUpdate(h.effectiveCompletionTimeout(), func(ctx context.Context) error {
			return h.tasks.Complete(ctx, taskID, statusCode, json.RawMessage(body))
		})
		if err != nil {
			logger.L().Error("image_task.complete_store_failed", zap.String("task_id", taskID), zap.Error(err))
			h.failTask(taskID, http.StatusBadGateway, imageTaskErrorPayload("api_error", "failed to finalize generated image"))
		}
		return
	}
	h.failTask(taskID, statusCode, extractImageTaskError(body))
}

func (h *AsyncImageHandler) failTask(taskID string, statusCode int, taskErr json.RawMessage) {
	if err := runBoundedImageTaskUpdate(h.effectiveFailureTimeout(), func(ctx context.Context) error {
		return h.tasks.Fail(ctx, taskID, statusCode, taskErr)
	}); err != nil {
		logger.L().Error("image_task.failure_store_failed", zap.String("task_id", taskID), zap.Error(err))
	}
}

func runBoundedImageTaskUpdate(timeout time.Duration, update func(context.Context) error) error {
	if timeout <= 0 {
		timeout = defaultImageTaskFailureTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				result <- fmt.Errorf("image task update panicked: %v", recovered)
			}
		}()
		result <- update(ctx)
	}()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *AsyncImageHandler) effectiveCompletionTimeout() time.Duration {
	if h != nil && h.completionTimeout > 0 {
		return h.completionTimeout
	}
	return defaultImageTaskCompletionTimeout
}

func (h *AsyncImageHandler) effectiveFailureTimeout() time.Duration {
	if h != nil && h.failureTimeout > 0 {
		return h.failureTimeout
	}
	return defaultImageTaskFailureTimeout
}

func newAsyncImageContext(c *gin.Context, body []byte, timeoutDuration time.Duration) (*gin.Context, *httptest.ResponseRecorder, context.CancelFunc, error) {
	// The task keeps body after Submit returns and the ingress reservation is
	// released, so it holds the body, and whatever it buffers, on its own one.
	retained, releaseBody, err := pkghttputil.DetachRequestBodyMemory(c.Request.Context(), int64(len(body)))
	if err != nil {
		return nil, nil, nil, err
	}
	base := context.WithoutCancel(retained)
	executionCtx, cancelExecution := context.WithTimeout(base, timeoutDuration)
	cancel := func() {
		cancelExecution()
		releaseBody()
	}
	request := c.Request.Clone(executionCtx)
	request.Body = pkghttputil.NewPrereadBody(body)
	request.GetBody = func() (io.ReadCloser, error) {
		return pkghttputil.NewPrereadBody(body), nil
	}
	request.ContentLength = int64(len(body))
	request.URL.Path = strings.TrimSuffix(request.URL.Path, "/async")

	taskCtx := c.Copy()
	taskCtx.Set("async_image_task", true)
	recorder := httptest.NewRecorder()
	recorderCtx, _ := gin.CreateTestContext(recorder)
	taskCtx.Writer = recorderCtx.Writer
	taskCtx.Request = request
	return taskCtx, recorder, cancel, nil
}

func asyncImageRequestStreams(contentType string, body []byte) bool {
	if isMultipartImagesContentType(contentType) {
		return false
	}
	var envelope struct {
		Stream bool `json:"stream"`
	}
	return json.Unmarshal(body, &envelope) == nil && envelope.Stream
}

func imageTaskPollURL(submitPath, taskID string) string {
	if strings.HasPrefix(submitPath, "/v1/") {
		return "/v1/images/tasks/" + taskID
	}
	return "/images/tasks/" + taskID
}

func extractImageTaskError(body []byte) json.RawMessage {
	if json.Valid(body) {
		var envelope struct {
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(body, &envelope) == nil && len(envelope.Error) > 0 && json.Valid(envelope.Error) {
			return envelope.Error
		}
		return json.RawMessage(body)
	}
	return imageTaskErrorPayload("api_error", "image generation failed")
}

func imageTaskErrorPayload(errorType, message string) json.RawMessage {
	data, _ := json.Marshal(gin.H{"type": errorType, "message": message})
	return data
}

func imageTaskError(c *gin.Context, err error) {
	status := infraerrors.Code(err)
	code := infraerrors.Reason(err)
	message := infraerrors.Message(err)
	if status <= 0 {
		status = http.StatusInternalServerError
	}
	if strings.TrimSpace(code) == "" {
		code = "IMAGE_TASK_ERROR"
	}
	imageTaskJSONError(c, status, code, message)
}

func imageTaskJSONError(c *gin.Context, status int, code, message string) {
	c.Header("Cache-Control", "no-store")
	c.JSON(status, gin.H{"error": gin.H{"type": code, "code": code, "message": message}})
}
