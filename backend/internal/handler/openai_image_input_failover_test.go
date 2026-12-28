//go:build unit

package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const imageInputUnsupportedBody = `{"error":{"message":"Image input is not supported yet","type":"invalid_request_error"}}`

func imageUnsupported400() *http.Response {
	return &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(imageInputUnsupportedBody)),
	}
}

// 回归：选中不支持图片的账号时必须换到同组其他账号；全部不支持时才返回上游原始 400。
func TestOpenAIResponses_ImageInputUnsupportedFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const body = `{"model":"gpt-6-astra","stream":false,"input":[{"role":"user","content":[{"type":"input_image","image_url":"data:image/png;base64,iVBORw0KGgo="}]}]}`

	t.Run("switches account", func(t *testing.T) {
		upstream := newAstraProCapturedUpstream(imageUnsupported400(), astra200())
		h := newOpenAIResponsesFailoverTestHandler(t, upstream)
		c, rec := newAstraProFailoverContext(t, body)

		h.Responses(c)

		_, accountIDs, bodies := upstream.snapshot()
		assertAstraProAccountSwitch(t, accountIDs)
		require.Contains(t, string(bodies[1]), "input_image", "换号后必须保留图片")
		require.Equal(t, http.StatusOK, rec.Code)
		require.NotContains(t, rec.Body.String(), "not supported")
	})

	t.Run("exhausted keeps original error", func(t *testing.T) {
		upstream := newAstraProCapturedUpstream(imageUnsupported400(), imageUnsupported400())
		h := newOpenAIResponsesFailoverTestHandler(t, upstream)
		c, rec := newAstraProFailoverContext(t, body)

		h.Responses(c)

		_, accountIDs, _ := upstream.snapshot()
		assertAstraProAccountSwitch(t, accountIDs)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, "Image input is not supported yet", gjson.Get(rec.Body.String(), "error.message").String())
	})
}

func TestImageInputUnsupportedExhausted_KeepsMessageAcrossFormats(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &OpenAIGatewayHandler{}
	for name, write := range map[string]func(*gin.Context, *service.UpstreamFailoverError, bool){
		"responses": h.handleFailoverExhausted,
		"messages":  h.handleAnthropicFailoverExhausted,
	} {
		for _, started := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/"+name, nil)
				write(c, &service.UpstreamFailoverError{
					StatusCode: http.StatusBadRequest, ResponseBody: []byte(imageInputUnsupportedBody),
				}, started)
				if !started {
					require.Equal(t, http.StatusBadRequest, rec.Code)
				}
				require.Contains(t, rec.Body.String(), "Image input is not supported yet")
				require.Contains(t, rec.Body.String(), "invalid_request")
			})
		}
	}
}
