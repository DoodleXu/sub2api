<template>
  <AppLayout>
    <div class="web-console mx-auto flex h-[calc(100vh-8rem)] max-w-7xl gap-4">
      <aside class="hidden w-72 shrink-0 overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900 lg:flex lg:flex-col">
        <div class="border-b border-gray-100 p-4 dark:border-dark-700">
          <button type="button" class="btn btn-primary w-full" @click="startSession">
            <Icon name="plus" size="sm" class="mr-2" />
            创建新会话
          </button>
        </div>
        <div class="flex-1 space-y-1 overflow-y-auto p-3">
          <button
            v-for="session in sessions"
            :key="session.id"
            type="button"
            class="w-full rounded-lg px-3 py-2 text-left transition-colors"
            :class="session.id === currentSessionId
              ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-200'
              : 'text-gray-700 hover:bg-gray-50 dark:text-gray-300 dark:hover:bg-dark-800'"
            @click="selectSession(session.id)"
          >
            <span class="block truncate text-sm font-medium">{{ session.title }}</span>
            <p class="mt-1 truncate text-xs text-gray-400">
              {{ formatSessionTime(session.updated_at) }}
            </p>
          </button>
        </div>
        <div class="border-t border-gray-100 p-[14px] dark:border-dark-700">
          <button type="button" class="btn btn-secondary h-[50px] w-full" @click="deleteCurrentSession" :disabled="!currentSession">
            <Icon name="trash" size="sm" class="mr-2" />
            删除当前会话
          </button>
        </div>
      </aside>

      <section class="flex min-w-0 flex-1 flex-col overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900">
        <div class="border-b border-gray-100 p-4 dark:border-dark-700">
          <div class="mb-3 flex items-center gap-2 lg:hidden">
            <Select
              v-model="currentSessionId"
              :options="sessionOptions"
              aria-label="切换会话"
              class="web-console-control min-w-0 flex-1"
            />
            <button
              type="button"
              class="btn btn-secondary shrink-0 px-3"
              title="新建会话"
              aria-label="新建会话"
              @click="startSession"
            >
              <Icon name="plus" size="sm" />
            </button>
            <button
              type="button"
              class="btn btn-secondary shrink-0 px-3"
              title="删除当前会话"
              aria-label="删除当前会话"
              :disabled="!currentSession"
              @click="deleteCurrentSession"
            >
              <Icon name="trash" size="sm" />
            </button>
          </div>
          <div class="flex flex-col gap-3 xl:flex-row xl:items-end">
            <div class="grid flex-1 grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3">
              <label class="block">
                <span class="input-label">API 端点</span>
                <Select
                  v-model="selectedEndpoint"
                  :options="endpointSelectOptions"
                  aria-label="API 端点"
                  class="web-console-control"
                />
                <p v-if="externalEndpointHost" class="mt-1 text-xs text-amber-600 dark:text-amber-400" data-testid="external-endpoint-warning">
                  该端点不在本站（{{ externalEndpointHost }}），提交和查询时会把所选 API Key 发送给它。
                </p>
              </label>
              <label class="block">
                <span class="input-label">API Key / 额度</span>
                <Select
                  v-model="selectedKeyId"
                  :options="apiKeySelectOptions"
                  aria-label="API Key / 额度"
                  class="web-console-control"
                />
                <p v-if="keyCompatibilityMessage" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
                  {{ keyCompatibilityMessage }}
                </p>
              </label>
              <label class="block">
                <span class="input-label">模型</span>
                <Select
                  v-model="model"
                  :options="modelOptions"
                  aria-label="模型"
                  class="web-console-control"
                />
              </label>
            </div>
          </div>
          <div v-if="selectedKey" class="mt-3 flex flex-wrap gap-2 text-xs text-gray-500 dark:text-gray-400">
            <span class="rounded bg-gray-100 px-2 py-1 dark:bg-dark-800">{{ isSubscriptionType(selectedKey.group?.subscription_type) ? '订阅额度优先' : '账户余额' }}</span>
            <span v-if="selectedKey.quota > 0" class="rounded bg-gray-100 px-2 py-1 dark:bg-dark-800">
              Key 额度 ${{ selectedKey.quota_used.toFixed(2) }} / ${{ selectedKey.quota.toFixed(2) }}
            </span>
            <span class="rounded bg-gray-100 px-2 py-1 dark:bg-dark-800">{{ selectedKey.group?.platform || '未分组' }}</span>
          </div>
          <div class="mt-3 space-y-3">
            <div class="flex flex-wrap items-center gap-3">
              <div class="flex rounded-lg border border-gray-200 p-1 dark:border-dark-700">
                <button
                  type="button"
                  class="rounded-md px-3 py-2 text-sm font-medium"
                  :class="imageTaskMode === 'generate' ? 'bg-primary-600 text-white' : 'text-gray-600 dark:text-gray-300'"
                  @click="setImageTaskMode('generate')"
                >
                  生成
                </button>
                <button
                  type="button"
                  class="rounded-md px-3 py-2 text-sm font-medium"
                  :class="imageTaskMode === 'edit' ? 'bg-primary-600 text-white' : 'text-gray-600 dark:text-gray-300'"
                  @click="setImageTaskMode('edit')"
                >
                  编辑
                </button>
              </div>
              <button type="button" class="btn btn-secondary h-[42px]" @click="referenceFileInput?.click()">
                <Icon name="upload" size="sm" class="mr-2" />
                添加参考图
              </button>
              <input ref="referenceFileInput" class="sr-only" type="file" :accept="SUPPORTED_REFERENCE_IMAGE_ACCEPT" multiple @change="handleReferenceFilesChange" />
              <button type="button" class="btn btn-secondary h-[42px]" @click="maskFileInput?.click()">
                <Icon name="upload" size="sm" class="mr-2" />
                上传蒙版
              </button>
              <input ref="maskFileInput" class="sr-only" type="file" accept="image/png" @change="handleMaskFileChange" />
              <button
                v-if="modelCapabilities.markup"
                type="button"
                class="btn btn-secondary h-[42px]"
                title="透明 PNG 标注层：在透明画布上圈画、标注要修改的位置，尺寸与第一张参考图一致；不能与蒙版同时使用"
                @click="markupFileInput?.click()"
              >
                <Icon name="upload" size="sm" class="mr-2" />
                上传标注层
              </button>
              <input ref="markupFileInput" class="sr-only" type="file" accept="image/png" @change="handleMarkupFileChange" />
            </div>
            <div v-if="referenceImages.length" class="flex gap-2 overflow-x-auto rounded-lg border border-gray-200 bg-gray-50 p-2 dark:border-dark-700 dark:bg-dark-950">
              <figure
                v-for="(reference, referenceIndex) in referenceImages"
                :key="`${reference.name || 'reference'}-${referenceIndex}-${reference.data_url.slice(0, 48)}`"
                class="relative h-20 w-20 shrink-0 overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900"
                :title="reference.name || `参考图 ${referenceIndex + 1}`"
              >
                <img :src="reference.data_url" :alt="reference.name || `参考图 ${referenceIndex + 1}`" class="h-full w-full object-cover" />
                <button
                  type="button"
                  class="absolute right-1 top-1 rounded bg-black/60 p-1 text-white hover:bg-black/75"
                  title="移除参考图"
                  @click="removeReferenceImage(referenceIndex)"
                >
                  <Icon name="x" size="xs" />
                </button>
              </figure>
            </div>
            <div v-if="maskImage" class="flex items-center gap-3 rounded-lg border border-gray-200 bg-gray-50 p-2 dark:border-dark-700 dark:bg-dark-950">
              <figure
                class="relative h-20 w-20 shrink-0 overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900"
                :title="maskImage.name || '蒙版'"
              >
                <img :src="maskImage.data_url" :alt="maskImage.name || '蒙版'" class="h-full w-full object-cover" />
                <button
                  type="button"
                  class="absolute right-1 top-1 rounded bg-black/60 p-1 text-white hover:bg-black/75"
                  title="移除蒙版"
                  @click="removeMaskImage"
                >
                  <Icon name="x" size="xs" />
                </button>
              </figure>
              <div class="min-w-0 text-sm">
                <p class="font-medium text-gray-700 dark:text-gray-200">蒙版</p>
                <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ maskImage.name || '未命名图片' }}</p>
              </div>
            </div>
            <div v-if="markupImage" class="flex items-center gap-3 rounded-lg border border-gray-200 bg-gray-50 p-2 dark:border-dark-700 dark:bg-dark-950" data-testid="markup-preview">
              <figure
                class="relative h-20 w-20 shrink-0 overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900"
                :title="markupImage.name || '标注层'"
              >
                <img :src="markupImage.data_url" :alt="markupImage.name || '标注层'" class="h-full w-full object-contain" />
                <button
                  type="button"
                  class="absolute right-1 top-1 rounded bg-black/60 p-1 text-white hover:bg-black/75"
                  title="移除标注层"
                  @click="removeMarkupImage"
                >
                  <Icon name="x" size="xs" />
                </button>
              </figure>
              <div class="min-w-0 text-sm">
                <p class="font-medium text-gray-700 dark:text-gray-200">标注层</p>
                <p class="truncate text-xs text-gray-500 dark:text-gray-400">{{ markupImage.name || '未命名图片' }}</p>
              </div>
            </div>
            <div class="grid grid-cols-2 gap-3 md:grid-cols-4" :class="modelCapabilities.complexity ? 'xl:grid-cols-8' : 'xl:grid-cols-7'">
              <label class="block">
                <span class="input-label">尺寸</span>
                <Select v-model="imageSize" :options="imageSizeOptions" aria-label="尺寸" class="web-console-control" />
              </label>
              <label class="block" :title="imageSize ? '已指定尺寸，比例不再生效' : ''">
                <span class="input-label">比例</span>
                <Select v-model="imageRatio" :options="imageRatioOptions" aria-label="比例" :disabled="Boolean(imageSize)" class="web-console-control" />
              </label>
              <label class="block">
                <span class="input-label">质量</span>
                <Select v-model="imageQuality" :options="imageQualityOptions" aria-label="质量" class="web-console-control" />
              </label>
              <label v-if="modelCapabilities.complexity" class="block" title="规划构图投入的计算量，与渲染质量相互独立">
                <span class="input-label">构图复杂度</span>
                <Select v-model="imageComplexity" :options="imageComplexityOptions" aria-label="构图复杂度" class="web-console-control" />
              </label>
              <label class="block">
                <span class="input-label">背景</span>
                <Select v-model="imageBackground" :options="imageBackgroundOptions" aria-label="背景" class="web-console-control" />
              </label>
              <label class="block">
                <span class="input-label">格式</span>
                <Select v-model="imageOutputFormat" :options="imageOutputFormatOptions" aria-label="格式" class="web-console-control" />
              </label>
              <label class="block">
                <span class="input-label">压缩</span>
                <input v-model.number="imageOutputCompression" class="input web-console-control" type="number" min="0" max="100" step="1" :disabled="!imageCompressionSupported" @change="clampImageOutputCompression" />
              </label>
              <label class="block" :title="imageOutputFormat === 'svg' ? 'SVG 每次只能生成 1 张' : ''">
                <span class="input-label">张数</span>
                <input v-model.number="imageCount" class="input web-console-control" type="number" min="1" :max="imageCountMax" step="1" :disabled="imageCountMax === 1" @change="clampImageCount" />
              </label>
            </div>
            <div v-if="imageOutputFormat === 'gif'" class="grid grid-cols-2 gap-3 md:grid-cols-4" data-testid="gif-options">
              <label class="block" :title="`${WEB_CONSOLE_GIF_FRAME_COUNT.min}–${WEB_CONSOLE_GIF_FRAME_COUNT.max} 帧`">
                <span class="input-label">GIF 帧数</span>
                <input
                  v-model.number="imageGifFrameCount"
                  class="input web-console-control"
                  type="number"
                  :min="WEB_CONSOLE_GIF_FRAME_COUNT.min"
                  :max="WEB_CONSOLE_GIF_FRAME_COUNT.max"
                  step="1"
                  aria-label="GIF 帧数"
                  @change="clampImageGifOptions"
                />
              </label>
              <label class="block" :title="`每帧 ${WEB_CONSOLE_GIF_FRAME_DURATION_MS.min}–${WEB_CONSOLE_GIF_FRAME_DURATION_MS.max} 毫秒，按 10 毫秒取整`">
                <span class="input-label">每帧时长（毫秒）</span>
                <input
                  v-model.number="imageGifFrameDuration"
                  class="input web-console-control"
                  type="number"
                  :min="WEB_CONSOLE_GIF_FRAME_DURATION_MS.min"
                  :max="WEB_CONSOLE_GIF_FRAME_DURATION_MS.max"
                  :step="WEB_CONSOLE_GIF_FRAME_DURATION_MS.step"
                  aria-label="每帧时长"
                  @change="clampImageGifOptions"
                />
              </label>
            </div>
            <p v-if="imageOutputFormat === 'gif' || imageOutputFormat === 'svg'" class="text-xs text-amber-600 dark:text-amber-400" data-testid="native-format-warning">
              {{ imageOutputFormat === 'gif' ? 'GIF 动图' : 'SVG 矢量' }}输出依赖上游账号权限，可能不可用；上游也可能改按 PNG 返回，下载时以实际格式命名。{{ imageOutputFormat === 'gif' ? '不支持蒙版与压缩率。' : '仅生成模式可用，每次 1 张，不支持压缩率。' }}
            </p>
          </div>
        </div>

        <div ref="messagePanel" class="flex-1 space-y-4 overflow-y-auto bg-gray-50 p-4 dark:bg-dark-950">
          <div v-if="!currentSession || currentSession.messages.length === 0" class="flex h-full items-center justify-center text-center">
            <div>
              <Icon name="sparkles" size="xl" class="mx-auto text-primary-500" />
              <h2 class="mt-3 text-lg font-semibold text-gray-900 dark:text-white">开始一次生图</h2>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">选择端点和 API Key 后即可使用当前账户额度。</p>
            </div>
          </div>

          <div
            v-for="message in currentSession?.messages || []"
            :key="message.id"
            class="flex"
            :class="message.role === 'user' ? 'justify-end' : 'justify-start'"
          >
            <div
              class="max-w-[88%] rounded-lg px-4 py-3 shadow-sm"
              :class="[
                message.role === 'user'
                  ? 'bg-primary-600 text-white'
                  : 'border border-gray-200 bg-white text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-gray-100',
                message.images?.length ? 'w-fit' : '',
              ]"
            >
              <div
                v-if="isImageGenerationInProgress(message)"
                class="flex min-h-24 min-w-64 flex-col items-center justify-center gap-3 text-center"
                role="status"
                aria-live="polite"
              >
                <span class="relative flex h-10 w-10 items-center justify-center rounded-full bg-primary-50 text-primary-600 dark:bg-primary-900/30 dark:text-primary-300">
                  <span class="absolute h-full w-full animate-ping rounded-full bg-primary-300/40 dark:bg-primary-500/30"></span>
                  <Icon name="refresh" size="md" class="relative animate-spin" />
                </span>
                <span class="text-sm text-gray-600 dark:text-gray-300">{{ message.content || pendingImageContent() }}</span>
              </div>
              <p v-else-if="message.content" class="whitespace-pre-wrap text-sm leading-6">{{ message.content }}</p>
              <div
                v-if="message.images?.length"
                class="mt-3 grid grid-cols-1 gap-3"
                :class="message.images.length > 1 ? 'sm:grid-cols-2' : 'sm:grid-cols-1'"
              >
                <figure
                  v-for="(image, imageIndex) in message.images"
                  :key="`${message.id}-${imageIndex}-${image.url}`"
                  class="w-full max-w-[20rem] overflow-hidden rounded-lg border border-gray-200 bg-gray-50 dark:border-dark-700 dark:bg-dark-800"
                >
                  <img v-if="image.url" :src="image.url" :alt="image.alt || message.content" class="aspect-square w-full object-contain" />
                  <div v-else class="flex aspect-square w-full items-center justify-center px-4 text-center text-xs text-gray-500 dark:text-gray-400">
                    {{ image.unavailable ? '本地图片缓存不可用' : '正在读取本地图片缓存...' }}
                  </div>
                  <div class="flex items-center justify-between gap-2 border-t border-gray-200 px-2 py-2 dark:border-dark-700">
                    <span class="truncate text-xs text-gray-500 dark:text-gray-400">{{ imageLabel(message, imageIndex) }}</span>
                    <div class="flex shrink-0 items-center gap-1">
                      <button
                        type="button"
                        class="rounded-md p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-gray-100"
                        title="下载图片"
                        @click="downloadImage(image, message, imageIndex)"
                      >
                        <Icon name="download" size="sm" />
                      </button>
                      <button
                        type="button"
                        class="rounded-md p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-gray-100"
                        title="用作参考图"
                        @click="useImageAsReference(image, message, imageIndex)"
                      >
                        <Icon name="upload" size="sm" />
                      </button>
                    </div>
                  </div>
                </figure>
              </div>
              <div v-if="message.role === 'assistant' && message.imageRequest && !isImageGenerationInProgress(message)" class="mt-3 flex justify-end">
                <button
                  type="button"
                  class="inline-flex items-center rounded-md border border-gray-200 px-2.5 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-dark-700 dark:text-gray-300 dark:hover:bg-dark-800"
                  :disabled="submitting || !selectedKey"
                  @click="regenerateImage(message)"
                >
                  <Icon name="refresh" size="sm" class="mr-1.5" :class="submitting ? 'animate-spin' : ''" />
                  重新生成
                </button>
              </div>
            </div>
          </div>
        </div>

        <form class="border-t border-gray-100 p-[14px] dark:border-dark-700" @submit.prevent="submit">
          <div v-if="errorMessage" class="mb-3 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-800 dark:bg-red-900/20 dark:text-red-300">
            {{ errorMessage }}
          </div>
          <div class="flex items-center gap-3">
            <textarea
              v-model="prompt"
              class="input h-[50px] min-h-[50px] flex-1 resize-none overflow-y-auto"
              :placeholder="imageTaskMode === 'edit' ? '描述你想怎样编辑参考图...' : '描述你想生成的图片...'"
              @keydown.enter.exact="handlePromptEnter"
              @paste="handlePromptPaste"
            />
            <button type="submit" class="btn btn-primary h-[50px] self-center" :disabled="submitting || !canSubmit">
              <Icon :name="submitting ? 'refresh' : 'arrowRight'" size="md" :class="submitting ? 'mr-2 animate-spin' : 'mr-2'" />
              {{ submitting ? '处理中' : imageTaskMode === 'edit' ? '编辑' : '生成' }}
            </button>
          </div>
        </form>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { asyncImageTasksAPI, keysAPI } from '@/api'
import type { AsyncImageTaskAsset } from '@/api/asyncImageTasks'
import { AsyncImageTaskAPIError, isTerminalAsyncImageTaskError } from '@/api/asyncImageTasks'
import { useAppStore } from '@/stores/app'
import { isSubscriptionType } from '@/utils/subscriptionType'
import type { ApiKey } from '@/types'
import {
  createWebConsoleMessageId,
  createWebConsoleSession,
  loadWebConsolePreferences,
  loadWebConsoleSessions,
  saveWebConsolePreferences,
  saveWebConsoleSessions,
  titleFromPrompt,
  webConsoleSessionsBeyondLimit,
} from '@/features/web-console/storage'
import { isWebConsoleOpenAICompatibleEndpoint, webConsoleErrorMessage, webConsoleExternalEndpointHost } from '@/features/web-console/utils'
import {
  DEFAULT_WEB_CONSOLE_IMAGE_MODEL,
  WEB_CONSOLE_GIF_FRAME_COUNT,
  WEB_CONSOLE_GIF_FRAME_DURATION_MS,
  WEB_CONSOLE_IMAGE_RATIOS,
  clampWebConsoleGifFrameCount,
  clampWebConsoleGifFrameDuration,
  pickWebConsoleImageModel,
  sanitizeWebConsoleImageOptionsForModel,
  webConsoleImageBackgroundOptions,
  webConsoleImageComplexityOptions,
  webConsoleImageFormatSupportsCompression,
  webConsoleImageModelCapabilities,
  webConsoleImageModelOptions,
  webConsoleImageOutputFormatOptions,
  webConsoleImageQualityOptions,
  webConsoleImageRequestConflict,
  webConsoleImageSizeOptions,
} from '@/features/web-console/imageModels'
import { pngImageInfo } from '@/features/web-console/pngInfo'
import type {
  WebConsoleImage,
  WebConsoleImageOptions,
  WebConsoleImageReference,
  WebConsoleImageRequest,
  WebConsoleImageTaskMode,
  WebConsoleMessage,
  WebConsoleSession,
} from '@/features/web-console/types'

interface EndpointOption {
  name: string
  endpoint: string
  description?: string
}

interface ImageEditPayload {
  referenceImages: WebConsoleImageReference[]
  maskImage: WebConsoleImageReference | null
  markupImage: WebConsoleImageReference | null
}

const EMPTY_IMAGE_EDIT_PAYLOAD: Readonly<ImageEditPayload> = { referenceImages: [], maskImage: null, markupImage: null }

const SITE_ENDPOINT = '/'
const appStore = useAppStore()
const sessions = ref<WebConsoleSession[]>([])
const currentSessionId = ref('')
const apiKeys = ref<ApiKey[]>([])
const apiKeysLoaded = ref(false)
const preferences = loadWebConsolePreferences()
const selectedKeyId = ref(0)
const selectedEndpoint = ref('')
const model = ref(preferences.model || DEFAULT_WEB_CONSOLE_IMAGE_MODEL)
const listedModelIDs = ref<string[] | null>(null)
const imageTaskMode = ref<WebConsoleImageTaskMode>('generate')
const imageSize = ref('')
const imageRatio = ref('')
const imageQuality = ref('')
const imageComplexity = ref('')
const imageBackground = ref('')
const imageOutputFormat = ref('png')
const imageOutputCompression = ref(80)
const imageCount = ref(1)
const imageGifFrameCount = ref<number>(WEB_CONSOLE_GIF_FRAME_COUNT.default)
const imageGifFrameDuration = ref<number>(WEB_CONSOLE_GIF_FRAME_DURATION_MS.default)
const referenceImages = ref<WebConsoleImageReference[]>([])
const maskImage = ref<WebConsoleImageReference | null>(null)
const markupImage = ref<WebConsoleImageReference | null>(null)
const prompt = ref('')
const submitting = ref(false)
const errorMessage = ref('')
const messagePanel = ref<HTMLElement | null>(null)
const referenceFileInput = ref<HTMLInputElement | null>(null)
const maskFileInput = ref<HTMLInputElement | null>(null)
const markupFileInput = ref<HTMLInputElement | null>(null)
// 已删除/淘汰的会话 ID 在组件生命周期内一直保留：在途轮询醒来后据此放弃写回，避免把已删除会话重新插回列表。
const discardedSessionIds = new Set<string>()
const pollingImageTaskIds = new Set<string>()
const imageTaskPollingController = new AbortController()
let modelListController: AbortController | null = null
const restoringImageSessionIds = new Set<string>()
const pendingImageEditPayloads = new Map<string, ImageEditPayload>()
const IMAGE_REFERENCE_MAX_COUNT = 8
// OpenAI Images 编辑仅接受 PNG / JPEG / WebP；HEIC、AVIF、TIFF 等会在上游被拒绝且仍可能占用提交额度。
const SUPPORTED_REFERENCE_IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/webp']
const SUPPORTED_REFERENCE_IMAGE_ACCEPT = SUPPORTED_REFERENCE_IMAGE_TYPES.join(',')
const IMAGE_TASK_MAX_POLL_ATTEMPTS = 900
const IMAGE_REFERENCE_MAX_BYTES = 8 * 1024 * 1024
const IMAGE_REFERENCE_TOTAL_MAX_BYTES = 32 * 1024 * 1024
const IMAGE_CACHE_NAME = 'sub2api-web-console-images-v1'
const IMAGE_CACHE_KEY_PREFIX = '/__sub2api_web_console_image_cache__'
const IMAGE_EDIT_REFERENCE_CACHE_PREFIX = `${IMAGE_CACHE_KEY_PREFIX}/edit-references`
const runtimeImageObjectURLs = new Set<string>()

const publicSettings = computed(() => appStore.cachedPublicSettings)
const endpointOptions = computed<EndpointOption[]>(() => {
  const settings = publicSettings.value
  const items: EndpointOption[] = [{
    name: '主端点',
    endpoint: SITE_ENDPOINT,
    description: '站内相对路径',
  }]
  const add = (name: string, endpoint: string, description?: string) => {
    const value = endpoint.trim()
    if (!value || isSiteEndpoint(value) || !isAbsoluteHttpEndpoint(value) || !isWebConsoleOpenAICompatibleEndpoint(value) || items.some((item) => item.endpoint === value)) return
    items.push({ name, endpoint: value, description })
  }
  for (const endpoint of settings?.custom_endpoints || []) {
    add(endpoint.name || endpoint.endpoint, endpoint.endpoint, endpoint.description)
  }
  const defaultEndpoint = settings?.web_console_default_endpoint || ''
  if (!isSiteEndpoint(defaultEndpoint)) {
    add('默认端点', defaultEndpoint)
  }
  return items
})

const externalEndpointHost = computed(() => webConsoleExternalEndpointHost(
  requestEndpoint(selectedEndpoint.value),
  [publicSettings.value?.api_base_url],
))

function normalizedEndpoint(endpoint: string): string {
  return endpoint.trim().replace(/\/+$/, '')
}

function isSiteEndpoint(endpoint: string): boolean {
  if (endpoint.trim() === SITE_ENDPOINT) return true
  const apiBaseURL = normalizedEndpoint(publicSettings.value?.api_base_url || '')
  return Boolean(apiBaseURL && normalizedEndpoint(endpoint) === apiBaseURL)
}

function requestEndpoint(endpoint: string): string {
  return isSiteEndpoint(endpoint) ? SITE_ENDPOINT : endpoint
}

function isAbsoluteHttpEndpoint(endpoint: string): boolean {
  try {
    const parsed = new URL(endpoint)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}

// Composite group Keys are accepted too: the async Images submit endpoint
// resolves them to the concrete openai/grok provider by model route.
function compatiblePlatformsForEndpoint(endpoint: string): string[] {
  return isWebConsoleOpenAICompatibleEndpoint(endpoint) ? ['openai', 'composite'] : []
}

function platformLabel(platform: string): string {
  const labels: Record<string, string> = {
    openai: 'OpenAI',
    composite: '复合',
    anthropic: 'Anthropic',
    gemini: 'Gemini',
    antigravity: 'Antigravity',
  }
  return labels[platform] || platform
}

const activeApiKeys = computed(() => apiKeys.value.filter((key) => key.status === 'active'))
const compatibleEndpointPlatforms = computed(() => compatiblePlatformsForEndpoint(selectedEndpoint.value))
const compatibleApiKeys = computed(() => {
  const platforms = new Set(compatibleEndpointPlatforms.value)
  return activeApiKeys.value.filter((key) => {
    const platform = key.group?.platform?.trim().toLowerCase()
    return Boolean(platform && platforms.has(platform))
  })
})
const sessionOptions = computed<SelectOption[]>(() => sessions.value.map((session) => ({
  value: session.id,
  label: session.title,
})))
const endpointSelectOptions = computed<SelectOption[]>(() => endpointOptions.value.map((endpoint) => ({
  value: endpoint.endpoint,
  label: endpoint.name,
})))
const apiKeySelectOptions = computed<SelectOption[]>(() => [
  {
    value: 0,
    label: compatibleApiKeys.value.length > 0 ? '请选择 API Key' : '当前端点无可用 API Key',
  },
  ...compatibleApiKeys.value.map((key) => ({
    value: key.id,
    label: `${key.name} - ${key.group?.name || '未分组'}`,
  })),
])
const selectedKey = computed(() => compatibleApiKeys.value.find((key) => key.id === selectedKeyId.value) || null)
const keyCompatibilityMessage = computed(() => {
  if (!selectedEndpoint.value || compatibleApiKeys.value.length > 0) return ''
  const platforms = (compatibleEndpointPlatforms.value.length > 0 ? compatibleEndpointPlatforms.value : ['openai']).map(platformLabel).join(' / ')
  return `当前端点仅支持 ${platforms} 分组的 API Key，请切换端点或选择对应平台额度。`
})
const currentSession = computed(() => sessions.value.find((session) => session.id === currentSessionId.value) || null)
const canSubmit = computed(() => {
  if (!prompt.value.trim() || !selectedEndpoint.value || !selectedKey.value || !model.value.trim()) return false
  if (imageTaskMode.value === 'edit' && referenceImages.value.length === 0) return false
  return true
})
const modelOptions = computed(() => webConsoleImageModelOptions(listedModelIDs.value))
const modelCapabilities = computed(() => webConsoleImageModelCapabilities(model.value))
const imageSizeOptions = computed<SelectOption[]>(() => webConsoleImageSizeOptions(model.value))
const imageRatioOptions: SelectOption[] = [
  { value: '', label: '默认' },
  ...WEB_CONSOLE_IMAGE_RATIOS.map((ratio) => ({ value: ratio, label: ratio })),
]
const imageQualityOptions = computed<SelectOption[]>(() => webConsoleImageQualityOptions(model.value))
const imageComplexityOptions: SelectOption[] = webConsoleImageComplexityOptions()
const imageBackgroundOptions = computed<SelectOption[]>(() => webConsoleImageBackgroundOptions(model.value))
const imageOutputFormatOptions = computed<SelectOption[]>(() => webConsoleImageOutputFormatOptions(model.value, {
  background: imageBackground.value,
  mode: imageTaskMode.value,
}))
const imageCompressionSupported = computed(() => webConsoleImageFormatSupportsCompression(imageOutputFormat.value))
const imageCountMax = computed(() => imageOutputFormat.value === 'svg' ? 1 : 4)

let storageWarningShown = false

function isSessionDiscarded(session: WebConsoleSession): boolean {
  return discardedSessionIds.has(session.id)
}

function persistSessions(): void {
  const evicted = webConsoleSessionsBeyondLimit(sessions.value)
  if (evicted.length > 0) {
    const evictedIDs = new Set(evicted.map((session) => session.id))
    evicted.forEach(discardSessionResources)
    sessions.value = sessions.value.filter((session) => !evictedIDs.has(session.id))
  }
  if (!saveWebConsoleSessions(sessions.value) && !storageWarningShown) {
    storageWarningShown = true
    errorMessage.value = '浏览器本地存储空间不足，会话记录可能无法保存，请删除部分旧会话。'
  }
}

function sessionCacheKeys(session: WebConsoleSession): string[] {
  const keys = new Set<string>()
  for (const message of session.messages) {
    for (const image of message.images || []) {
      if (image.cacheKey) keys.add(image.cacheKey)
    }
    for (const reference of message.imageRequest?.referenceImages || []) {
      if (reference.cacheKey) keys.add(reference.cacheKey)
    }
    if (message.imageRequest?.maskImage?.cacheKey) keys.add(message.imageRequest.maskImage.cacheKey)
    if (message.imageRequest?.markupImage?.cacheKey) keys.add(message.imageRequest.markupImage.cacheKey)
  }
  return Array.from(keys)
}

// 删除或淘汰会话时同步释放内存中的 blob URL 与 Cache Storage 中的图片，避免浏览器缓存无限增长。
function discardSessionResources(session: WebConsoleSession): void {
  discardedSessionIds.add(session.id)
  for (const message of session.messages) {
    pendingImageEditPayloads.delete(message.id)
    for (const image of message.images || []) revokeRuntimeImageObjectURL(image.url)
  }
  const keys = sessionCacheKeys(session)
  if (keys.length > 0) void deleteCachedImages(keys)
}

function ensureSession(): WebConsoleSession {
  if (currentSession.value) return currentSession.value
  const session = createWebConsoleSession()
  sessions.value.unshift(session)
  currentSessionId.value = session.id
  persistSessions()
  return session
}

function startSession(): void {
  const session = createWebConsoleSession()
  sessions.value.unshift(session)
  currentSessionId.value = session.id
  persistSessions()
}

// 图片恢复与任务续查统一由 currentSessionId 的 watcher 负责，避免点击切换时重复触发。
function selectSession(sessionId: string): void {
  currentSessionId.value = sessionId
}

function touchSession(session: WebConsoleSession, titlePrompt?: string): void {
  if (isSessionDiscarded(session)) return
  session.updated_at = new Date().toISOString()
  if (titlePrompt && session.messages.length <= 1) {
    session.title = titleFromPrompt(titlePrompt, '创建新会话')
  }
  sessions.value = [
    session,
    ...sessions.value.filter((item) => item.id !== session.id),
  ]
  persistSessions()
}

function deleteCurrentSession(): void {
  const session = currentSession.value
  if (!session) return
  errorMessage.value = ''
  discardSessionResources(session)
  sessions.value = sessions.value.filter((item) => item.id !== session.id)
  const nextSession = sessions.value[0]
  if (nextSession) {
    currentSessionId.value = nextSession.id
  } else {
    const replacement = createWebConsoleSession()
    sessions.value.unshift(replacement)
    currentSessionId.value = replacement.id
  }
  persistSessions()
}

function clampInteger(value: unknown, min: number, max: number, fallback: number): number {
  const parsed = typeof value === 'number' ? value : Number(String(value ?? '').trim() || Number.NaN)
  if (!Number.isFinite(parsed)) return fallback
  return Math.min(Math.max(Math.trunc(parsed), min), max)
}

function clampImageCount(): void {
  imageCount.value = clampInteger(imageCount.value, 1, imageCountMax.value, 1)
}

function clampImageGifOptions(): void {
  imageGifFrameCount.value = clampWebConsoleGifFrameCount(imageGifFrameCount.value)
  imageGifFrameDuration.value = clampWebConsoleGifFrameDuration(imageGifFrameDuration.value)
}

// 0 是合法的压缩率，不能用 `|| 默认值` 把它吞掉。
function clampImageOutputCompression(): void {
  imageOutputCompression.value = clampInteger(imageOutputCompression.value, 0, 100, 80)
}

function setImageTaskMode(mode: WebConsoleImageTaskMode): void {
  imageTaskMode.value = mode
  if (mode === 'generate') {
    referenceImages.value = []
    maskImage.value = null
    markupImage.value = null
  }
}

function currentImageOptions(): WebConsoleImageOptions {
  clampImageCount()
  clampImageOutputCompression()
  clampImageGifOptions()
  const gif = imageOutputFormat.value === 'gif'
  return {
    size: imageSize.value,
    quality: imageQuality.value,
    ...(modelCapabilities.value.complexity && imageComplexity.value ? { complexity: imageComplexity.value } : {}),
    background: imageBackground.value,
    outputFormat: imageOutputFormat.value,
    count: imageCount.value,
    ratio: imageRatio.value,
    outputCompression: imageCompressionSupported.value ? imageOutputCompression.value : null,
    ...(gif ? { frameCount: imageGifFrameCount.value, frameDurationMs: imageGifFrameDuration.value } : {}),
  }
}

function createImageRequest(input: string): WebConsoleImageRequest {
  return {
    prompt: input,
    mode: imageTaskMode.value,
    model: model.value.trim(),
    options: currentImageOptions(),
    referenceImages: [],
    maskImage: null,
    markupImage: null,
  }
}

function dataURLBytes(dataURL: string, maxBytes?: number): { bytes: Uint8Array; mimeType: string } | null {
  const match = dataURL.match(/^data:([^;,]+);base64,(.*)$/)
  if (!match) return null
  try {
    // maxBytes 只解码头部（按 4 字符 base64 分组对齐），用于读取 PNG 头而不必解码整张图。
    const encoded = maxBytes ? match[2].slice(0, Math.ceil(maxBytes / 3) * 4) : match[2]
    const binary = atob(encoded)
    const bytes = new Uint8Array(binary.length)
    for (let index = 0; index < binary.length; index++) {
      bytes[index] = binary.charCodeAt(index)
    }
    return { bytes, mimeType: match[1] }
  } catch {
    return null
  }
}

function dataURLToBlob(dataURL: string): { blob: Blob; mimeType: string } | null {
  const parsed = dataURLBytes(dataURL)
  return parsed ? { blob: new Blob([parsed.bytes], { type: parsed.mimeType }), mimeType: parsed.mimeType } : null
}

type ImageEditReferenceKind = 'reference' | 'mask' | 'markup'

function imageEditReferenceCacheKey(sessionId: string, messageId: string, kind: ImageEditReferenceKind, index: number, name?: string): string {
  const encodedName = encodeURIComponent((name || 'image').slice(0, 120))
  return `${IMAGE_EDIT_REFERENCE_CACHE_PREFIX}/${encodeURIComponent(sessionId)}/${encodeURIComponent(messageId)}/${kind}/${index}?name=${encodedName}`
}

async function cacheImageEditReference(sessionId: string, messageId: string, kind: ImageEditReferenceKind, index: number, reference: WebConsoleImageReference): Promise<WebConsoleImageReference> {
  if (!reference.data_url?.startsWith('data:image/')) {
    return { ...reference, data_url: '' }
  }
  const cacheKey = reference.cacheKey || imageEditReferenceCacheKey(sessionId, messageId, kind, index, reference.name)
  const parsed = dataURLToBlob(reference.data_url)
  if (parsed) {
    await writeCachedImage(cacheKey, parsed.blob, parsed.mimeType)
  }
  return {
    name: reference.name,
    cacheKey,
    data_url: '',
  }
}

async function cacheImageEditPayloadForStorage(sessionId: string, messageId: string, payload: ImageEditPayload): Promise<ImageEditPayload> {
  const referenceImages: WebConsoleImageReference[] = []
  for (const [index, reference] of payload.referenceImages.entries()) {
    referenceImages.push(await cacheImageEditReference(sessionId, messageId, 'reference', index, reference))
  }
  return {
    referenceImages,
    maskImage: payload.maskImage ? await cacheImageEditReference(sessionId, messageId, 'mask', 0, payload.maskImage) : null,
    markupImage: payload.markupImage ? await cacheImageEditReference(sessionId, messageId, 'markup', 0, payload.markupImage) : null,
  }
}

async function imageReferenceForRequest(reference: WebConsoleImageReference): Promise<WebConsoleImageReference | null> {
  if (reference.data_url?.startsWith('data:image/')) return { ...reference }
  if (!reference.cacheKey) return null
  const cached = await readCachedImage(reference.cacheKey)
  if (!cached) return null
  return {
    name: reference.name,
    cacheKey: reference.cacheKey,
    data_url: await fileToDataURL(cached),
  }
}

async function resolveImageEditPayloadForRequest(message: WebConsoleMessage): Promise<ImageEditPayload> {
  const request = message.imageRequest
  if (!request || request.mode !== 'edit') {
    return { ...EMPTY_IMAGE_EDIT_PAYLOAD, referenceImages: [] }
  }
  const pending = pendingImageEditPayloads.get(message.id)
  if (pending) return pending
  const referenceImages: WebConsoleImageReference[] = []
  for (const reference of request.referenceImages || []) {
    const resolved = await imageReferenceForRequest(reference)
    if (resolved) {
      referenceImages.push(resolved)
    }
  }
  const maskImage = request.maskImage ? await imageReferenceForRequest(request.maskImage) : null
  const markupImage = request.markupImage ? await imageReferenceForRequest(request.markupImage) : null
  // 标注层缓存丢失时不能静默降级为普通编辑，否则会按无标注的提示词改图并扣费。
  if (request.markupImage && !markupImage) {
    throw new Error('该编辑请求的标注层缓存已失效，请重新上传标注层后再编辑。')
  }
  return { referenceImages, maskImage, markupImage }
}

async function ensureRecoverableImageEditPayload(message: WebConsoleMessage): Promise<void> {
  if (message.imageRequest?.mode !== 'edit') return
  const editPayload = await resolveImageEditPayloadForRequest(message)
  if (editPayload.referenceImages.length === 0) {
    throw new Error('该编辑请求的参考图缓存已失效，请重新添加参考图后再编辑。')
  }
  pendingImageEditPayloads.set(message.id, editPayload)
}

function currentImageEditPayload(): ImageEditPayload {
  if (imageTaskMode.value !== 'edit') {
    return { ...EMPTY_IMAGE_EDIT_PAYLOAD, referenceImages: [] }
  }
  return {
    referenceImages: referenceImages.value.map((item) => ({ ...item })),
    maskImage: maskImage.value ? { ...maskImage.value } : null,
    markupImage: markupImage.value ? { ...markupImage.value } : null,
  }
}

function fileToDataURL(file: File | Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(reader.error || new Error('读取图片失败'))
    reader.readAsDataURL(file)
  })
}

function isImageFile(file: File): boolean {
  if (file.type.startsWith('image/')) return true
  return /\.(avif|bmp|gif|heic|heif|jpe?g|png|tiff?|webp)$/i.test(file.name)
}

function isSupportedReferenceImageFile(file: File): boolean {
  if (file.type) return SUPPORTED_REFERENCE_IMAGE_TYPES.includes(file.type.toLowerCase())
  return /\.(jpe?g|png|webp)$/i.test(file.name)
}


function imageDataURLByteSize(dataURL: string): number {
  const raw = dataURL.includes(',') ? dataURL.slice(dataURL.indexOf(',') + 1) : dataURL
  const compact = raw.trim()
  if (!compact) return 0
  const padding = compact.endsWith('==') ? 2 : compact.endsWith('=') ? 1 : 0
  return Math.max(0, Math.floor((compact.length * 3) / 4) - padding)
}

function imageReferenceTotalBytes(nextReferences = referenceImages.value, nextMask = maskImage.value, nextMarkup = markupImage.value): number {
  return [
    ...nextReferences.map((item) => item.data_url),
    ...(nextMask ? [nextMask.data_url] : []),
    ...(nextMarkup ? [nextMarkup.data_url] : []),
  ].reduce((sum, dataURL) => sum + imageDataURLByteSize(dataURL), 0)
}

function validateImageReferenceSize(byteSize: number): boolean {
  if (byteSize > IMAGE_REFERENCE_MAX_BYTES) {
    errorMessage.value = '单张参考图最大 8MiB。'
    return false
  }
  if (imageReferenceTotalBytes() + byteSize > IMAGE_REFERENCE_TOTAL_MAX_BYTES) {
    errorMessage.value = '参考图总大小最大 32MiB。'
    return false
  }
  return true
}

function imageAssetCacheKey(asset: AsyncImageTaskAsset): string {
  const version = asset.sha256 || `${asset.bytes || 0}-${asset.extension || asset.mime_type || 'image'}`
  return `${IMAGE_CACHE_KEY_PREFIX}/${asset.id}?v=${encodeURIComponent(version)}`
}

function trackImageObjectURL(url: string): string {
  runtimeImageObjectURLs.add(url)
  return url
}

function isTrackedRuntimeImageObjectURL(url?: string): boolean {
  return Boolean(url && runtimeImageObjectURLs.has(url))
}

function revokeRuntimeImageObjectURL(url?: string): void {
  if (!url || !runtimeImageObjectURLs.delete(url)) return
  URL.revokeObjectURL(url)
}

function revokeRuntimeImageObjectURLs(): void {
  for (const url of runtimeImageObjectURLs) {
    URL.revokeObjectURL(url)
  }
  runtimeImageObjectURLs.clear()
}

function replaceMessageImages(message: WebConsoleMessage, images: WebConsoleImage[]): void {
  const nextURLs = new Set(images.map((image) => image.url).filter(Boolean))
  for (const image of message.images || []) {
    if (nextURLs.has(image.url)) continue
    revokeRuntimeImageObjectURL(image.url)
  }
  message.images = images
}

async function openImageCache(): Promise<Cache | null> {
  if (typeof window === 'undefined' || !('caches' in window)) return null
  try {
    return await window.caches.open(IMAGE_CACHE_NAME)
  } catch {
    return null
  }
}

async function readCachedImage(cacheKey: string): Promise<Blob | null> {
  if (!cacheKey) return null
  const cache = await openImageCache()
  if (!cache) return null
  const cached = await cache.match(cacheKey)
  if (!cached) return null
  return cached.blob()
}

async function writeCachedImage(cacheKey: string, blob: Blob, mimeType: string): Promise<void> {
  const cache = await openImageCache()
  if (!cache) return
  try {
    await cache.put(cacheKey, new Response(blob, {
      headers: mimeType ? { 'Content-Type': mimeType } : undefined,
    }))
  } catch {
    // Cache writes are a bandwidth optimization; a quota/privacy failure must not hide the image.
  }
}

async function deleteCachedImages(cacheKeys: string[]): Promise<void> {
  const cache = await openImageCache()
  if (!cache || typeof cache.delete !== 'function') return
  await Promise.all(cacheKeys.map((cacheKey) => cache.delete(cacheKey).catch(() => false)))
}

function imageFromBlob(blob: Blob, image: Omit<WebConsoleImage, 'url'>): WebConsoleImage {
  return {
    ...image,
    url: trackImageObjectURL(URL.createObjectURL(blob)),
    unavailable: false,
  }
}

async function materializeImageAsset(asset: AsyncImageTaskAsset, alt?: string): Promise<WebConsoleImage> {
  if (asset.url?.startsWith('data:image/')) {
    return {
      url: asset.url,
      alt,
      assetId: asset.id,
      sha256: asset.sha256,
      mimeType: asset.mime_type,
      extension: asset.extension,
    }
  }
  const cacheKey = imageAssetCacheKey(asset)
  const baseImage: Omit<WebConsoleImage, 'url'> = {
    alt,
    assetId: asset.id,
    cacheKey,
    sha256: asset.sha256,
    mimeType: asset.mime_type,
    extension: asset.extension,
  }
  const cached = await readCachedImage(cacheKey)
  if (cached) {
    return imageFromBlob(cached, baseImage)
  }
  if (!asset.url) {
    return { ...baseImage, url: '', unavailable: true }
  }
  let response: Response
  try {
    response = await fetch(asset.url)
  } catch {
    // A cross-origin object URL can still be rendered by <img> even when bucket CORS
    // prevents JavaScript from reading its bytes for Cache Storage.
    return { ...baseImage, url: asset.url, unavailable: false }
  }
  if (!response.ok) throw new Error(`图片读取失败：HTTP ${response.status}`)
  const blob = await response.blob()
  await writeCachedImage(cacheKey, blob, asset.mime_type || blob.type)
  return imageFromBlob(blob, baseImage)
}

async function restoreCachedImage(image: WebConsoleImage): Promise<WebConsoleImage> {
  if (!image.cacheKey) return image
  if (isTrackedRuntimeImageObjectURL(image.url) && !image.unavailable) return image
  const cached = await readCachedImage(image.cacheKey)
  if (!cached) {
    if (/^https?:\/\//i.test(image.url)) {
      return { ...image, unavailable: false }
    }
    return { ...image, url: '', unavailable: true }
  }
  return imageFromBlob(cached, {
    alt: image.alt,
    assetId: image.assetId,
    cacheKey: image.cacheKey,
    sha256: image.sha256,
    mimeType: image.mimeType,
    extension: image.extension,
  })
}

async function materializeTaskImages(assets: AsyncImageTaskAsset[], alt?: string): Promise<WebConsoleImage[]> {
  const images: WebConsoleImage[] = []
  for (const asset of assets) {
    try {
      images.push(await materializeImageAsset(asset, alt))
    } catch {
      images.push({
        url: '',
        alt,
        assetId: asset.id,
        cacheKey: imageAssetCacheKey(asset),
        sha256: asset.sha256,
        mimeType: asset.mime_type,
        extension: asset.extension,
        unavailable: true,
      })
    }
  }
  return images
}

async function restoreCachedImagesForSession(session: WebConsoleSession): Promise<void> {
  if (restoringImageSessionIds.has(session.id)) return
  restoringImageSessionIds.add(session.id)
  let changed = false
  try {
    for (const message of session.messages) {
      if (!message.images?.length) continue
      const restored = await Promise.all(message.images.map(restoreCachedImage))
      if (restored.some((image, index) => image.url !== message.images?.[index]?.url || image.unavailable !== message.images?.[index]?.unavailable)) {
        replaceMessageImages(message, restored)
        changed = true
      }
    }
    if (changed) {
      persistSessions()
    }
  } finally {
    restoringImageSessionIds.delete(session.id)
  }
}

function addReferenceImage(reference: WebConsoleImageReference, byteSize = imageDataURLByteSize(reference.data_url)): boolean {
  if (!reference.data_url) return false
  const exists = referenceImages.value.some((item) => item.data_url === reference.data_url)
  if (exists) return true
  if (referenceImages.value.length >= IMAGE_REFERENCE_MAX_COUNT) {
    errorMessage.value = `最多添加 ${IMAGE_REFERENCE_MAX_COUNT} 张参考图。`
    return false
  }
  if (!validateImageReferenceSize(byteSize)) return false
  imageTaskMode.value = 'edit'
  referenceImages.value.push(reference)
  return true
}

async function addReferenceFiles(files: File[]): Promise<void> {
  const imageFiles = files.filter(isImageFile)
  if (imageFiles.length === 0) return
  errorMessage.value = ''
  const supportedFiles = imageFiles.filter(isSupportedReferenceImageFile)
  for (const file of supportedFiles) {
    if (!validateImageReferenceSize(file.size)) return
    if (!addReferenceImage({
      data_url: await fileToDataURL(file),
      name: file.name,
    }, file.size)) return
  }
  if (supportedFiles.length < imageFiles.length) {
    errorMessage.value = '参考图仅支持 PNG、JPEG、WebP 格式，已跳过不支持的文件。'
  }
}

async function handleReferenceFilesChange(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  await addReferenceFiles(Array.from(input.files || []))
  input.value = ''
}

// 蒙版与标注层都必须是带透明通道的 PNG；校验通过返回可提交的引用，失败时写入错误提示并返回 null。
async function readTransparentPngFile(event: Event, label: string, alphaHint: string, replacing: WebConsoleImageReference | null): Promise<WebConsoleImageReference | null> {
  const input = event.target as HTMLInputElement
  const file = Array.from(input.files || []).find(isImageFile)
  input.value = ''
  if (!file) return null
  if (file.type !== 'image/png' && !/\.png$/i.test(file.name)) {
    errorMessage.value = `${label}必须使用 PNG 图片。`
    return null
  }
  if (file.size > IMAGE_REFERENCE_MAX_BYTES) {
    errorMessage.value = '单张参考图最大 8MiB。'
    return null
  }
  // 替换已有的同类图片时，先扣掉旧图占用的字节。
  const existingBytes = imageReferenceTotalBytes() - (replacing ? imageDataURLByteSize(replacing.data_url) : 0)
  if (existingBytes + file.size > IMAGE_REFERENCE_TOTAL_MAX_BYTES) {
    errorMessage.value = '参考图总大小最大 32MiB。'
    return null
  }
  const dataURL = await fileToDataURL(file)
  const info = pngPrefixInfo(dataURL)
  if (!info) {
    errorMessage.value = `${label}不是有效的 PNG 图片。`
    return null
  }
  if (!info.hasAlpha) {
    errorMessage.value = alphaHint
    return null
  }
  return { data_url: dataURL, name: file.name }
}

async function handleMaskFileChange(event: Event): Promise<void> {
  if (markupImage.value) {
    (event.target as HTMLInputElement).value = ''
    errorMessage.value = '标注层不能与蒙版同时使用，请先移除标注层。'
    return
  }
  const reference = await readTransparentPngFile(event, '蒙版', '蒙版必须带透明通道（alpha），透明区域即需要重绘的位置。', maskImage.value)
  if (!reference) return
  errorMessage.value = ''
  imageTaskMode.value = 'edit'
  maskImage.value = reference
}

async function handleMarkupFileChange(event: Event): Promise<void> {
  if (maskImage.value) {
    (event.target as HTMLInputElement).value = ''
    errorMessage.value = '标注层不能与蒙版同时使用，请先移除蒙版。'
    return
  }
  const reference = await readTransparentPngFile(
    event,
    '标注层',
    '标注层必须是含透明像素的 PNG：只画标注，不要把标注合并到原图上。',
    markupImage.value,
  )
  if (!reference) return
  errorMessage.value = ''
  imageTaskMode.value = 'edit'
  markupImage.value = reference
}

const PNG_HEADER_SCAN_BYTES = 256 * 1024

function pngPrefixInfo(dataURL: string) {
  return pngImageInfo(dataURLBytes(dataURL, PNG_HEADER_SCAN_BYTES)?.bytes || new Uint8Array())
}

// 上游要求蒙版 / 标注层与第一张参考图尺寸一致；这里只在两者都能解析出 PNG 尺寸时做前置校验，避免白白提交失败任务。
function overlayDimensionMismatchMessage(overlay: WebConsoleImageReference | null, label: string): string {
  if (!overlay || referenceImages.value.length === 0) return ''
  const info = pngPrefixInfo(overlay.data_url)
  const reference = pngPrefixInfo(referenceImages.value[0].data_url)
  if (!info || !reference) return ''
  if (info.width === reference.width && info.height === reference.height) return ''
  return `${label}尺寸（${info.width}x${info.height}）必须与第一张参考图（${reference.width}x${reference.height}）一致。`
}

function returnToGenerateWhenEditInputsEmpty(): void {
  if (referenceImages.value.length === 0 && !maskImage.value && !markupImage.value && imageTaskMode.value === 'edit') {
    imageTaskMode.value = 'generate'
  }
}

function removeReferenceImage(index: number): void {
  referenceImages.value.splice(index, 1)
  returnToGenerateWhenEditInputsEmpty()
}

function removeMaskImage(): void {
  maskImage.value = null
  returnToGenerateWhenEditInputsEmpty()
}

function removeMarkupImage(): void {
  markupImage.value = null
  returnToGenerateWhenEditInputsEmpty()
}

async function handlePromptPaste(event: ClipboardEvent): Promise<void> {
  const files = Array.from(event.clipboardData?.files || []).filter(isImageFile)
  if (files.length === 0) return
  event.preventDefault()
  await addReferenceFiles(files)
}

// 中文/日文输入法用回车确认候选词时也会触发 keydown(Enter)，此时不能提交，否则会把半截提示词发出去并扣费。
function handlePromptEnter(event: KeyboardEvent): void {
  if (event.isComposing || event.keyCode === 229) return
  event.preventDefault()
  void submit()
}

function formatSessionTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleString()
}

async function scrollToBottom(): Promise<void> {
  await nextTick()
  if (messagePanel.value) {
    messagePanel.value.scrollTop = messagePanel.value.scrollHeight
  }
}

function assistantImageContent(result: { images: WebConsoleImage[]; text?: string }): string {
  return result.text || `已生成 ${result.images.length} 张图片。`
}

function pendingImageContent(): string {
  return '生图任务已提交，正在生成图片。'
}

function failedImageContent(message?: string): string {
  return message ? `生图失败：${message}` : '生图失败，请稍后重试。'
}

function terminalImageTaskContent(error: AsyncImageTaskAPIError): string {
  if (error.status === 404 || error.code === 'IMAGE_TASK_NOT_FOUND') {
    return '生图任务已过期或不存在，请重新生成。'
  }
  if (error.status === 401 || error.status === 403) {
    return '生图任务的查询权限已失效，请重新生成。'
  }
  return failedImageContent(error.message)
}

function stopTerminalImageTask(session: WebConsoleSession, message: WebConsoleMessage, error: AsyncImageTaskAPIError): void {
  message.status = 'failed'
  message.content = terminalImageTaskContent(error)
  message.imageTaskId = undefined
  message.imageTaskApiKeyId = undefined
  message.imageTaskEndpoint = undefined
  touchSession(session)
}

function waitingForOriginalImageTaskKeyContent(apiKeyID?: number): string {
  if (apiKeyID) {
    return `生图任务仍已保留，但原 API Key #${apiKeyID} 当前不可用。恢复或重新启用该 Key 后刷新页面即可继续查询。`
  }
  return '生图任务仍已保留，但本地没有记录原 API Key。请保留此任务并联系管理员恢复查询。'
}

function isUsableImageTaskKey(key: ApiKey, endpoint: string): boolean {
  const platform = key.group?.platform?.trim().toLowerCase()
  return key.status === 'active' && Boolean(platform && compatiblePlatformsForEndpoint(endpoint).includes(platform))
}

async function resolveOriginalImageTaskKey(message: WebConsoleMessage): Promise<ApiKey | null> {
  const apiKeyID = Number(message.imageTaskApiKeyId)
  if (!Number.isInteger(apiKeyID) || apiKeyID <= 0) return null
  const endpoint = message.imageTaskEndpoint || selectedEndpoint.value
  const loadedKey = apiKeys.value.find((key) => key.id === apiKeyID)
  if (loadedKey) return isUsableImageTaskKey(loadedKey, endpoint) ? loadedKey : null

  try {
    const exactKey = await keysAPI.getById(apiKeyID)
    return isUsableImageTaskKey(exactKey, endpoint) ? exactKey : null
  } catch {
    return null
  }
}

function keepImageTaskForKeyRecovery(session: WebConsoleSession, message: WebConsoleMessage): void {
  message.content = waitingForOriginalImageTaskKeyContent(message.imageTaskApiKeyId)
  touchSession(session)
}

function waitForNextImageTaskPoll(delayMs = 2000): Promise<boolean> {
  const signal = imageTaskPollingController.signal
  if (signal.aborted) return Promise.resolve(false)
  return new Promise((resolve) => {
    const onAbort = () => {
      window.clearTimeout(timeoutID)
      resolve(false)
    }
    const timeoutID = window.setTimeout(() => {
      signal.removeEventListener('abort', onAbort)
      resolve(true)
    }, delayMs)
    signal.addEventListener('abort', onAbort, { once: true })
  })
}

function isImageGenerationInProgress(message: WebConsoleMessage): boolean {
  return Boolean(message.imageRequest && (message.status === 'pending' || message.status === 'running' || message.status === 'processing'))
}

async function createImageTaskForMessage(session: WebConsoleSession, message: WebConsoleMessage): Promise<void> {
  if (!selectedKey.value || !message.imageRequest) return
  const editPayload = await resolveImageEditPayloadForRequest(message)
  const referenceImagePayload = message.imageRequest.mode === 'edit' ? editPayload.referenceImages : []
  const maskImagePayload = message.imageRequest.mode === 'edit' ? editPayload.maskImage : null
  if (message.imageRequest.mode === 'edit' && referenceImagePayload.length === 0) {
    throw new Error('该编辑请求的参考图缓存已失效，请重新添加参考图后再编辑。')
  }
  const { task } = await asyncImageTasksAPI.create({
    endpoint: requestEndpoint(selectedEndpoint.value),
    api_key: selectedKey.value.key,
    mode: message.imageRequest.mode || 'generate',
    model: message.imageRequest.model,
    prompt: message.imageRequest.prompt,
    options: message.imageRequest.options,
    reference_images: referenceImagePayload,
    mask_image: maskImagePayload,
    markup_image: message.imageRequest.mode === 'edit' ? editPayload.markupImage : null,
  })
  message.imageTaskId = task.task_id || task.id
  message.imageTaskApiKeyId = selectedKey.value.id
  message.imageTaskEndpoint = requestEndpoint(selectedEndpoint.value)
  message.status = task.status
  touchSession(session)
  void pollImageTask(session, message)
}

async function pollImageTask(session: WebConsoleSession, message: WebConsoleMessage): Promise<void> {
  if (!message.imageTaskId) return
  const signal = imageTaskPollingController.signal
  if (signal.aborted) return
  const taskID = String(message.imageTaskId)
  if (pollingImageTaskIds.has(taskID)) return
  pollingImageTaskIds.add(taskID)
  try {
    const taskKey = await resolveOriginalImageTaskKey(message)
    if (signal.aborted || isSessionDiscarded(session)) return
    if (!taskKey) {
      keepImageTaskForKeyRecovery(session, message)
      return
    }
    for (let attempt = 0; attempt < IMAGE_TASK_MAX_POLL_ATTEMPTS; attempt++) {
      if (signal.aborted || isSessionDiscarded(session)) return
      let task
      try {
        task = await asyncImageTasksAPI.get(
          requestEndpoint(message.imageTaskEndpoint || selectedEndpoint.value),
          taskKey.key,
          taskID,
          signal,
        )
      } catch (error) {
        if (signal.aborted || isSessionDiscarded(session)) return
        if (isTerminalAsyncImageTaskError(error)) {
          stopTerminalImageTask(session, message, error)
          return
        }
        if (!await waitForNextImageTaskPoll()) return
        continue
      }
      if (signal.aborted || isSessionDiscarded(session)) return
      if (!task) return
      const previousStatus = message.status
      message.status = task.status
      if (task.status === 'completed') {
        const images = await materializeTaskImages(asyncImageTasksAPI.taskAssets(task), message.imageRequest?.prompt)
        replaceMessageImages(message, images)
        message.content = assistantImageContent({ images })
        touchSession(session)
        await scrollToBottom()
        return
      }
      if (task.status === 'failed') {
        message.content = failedImageContent(task.error?.message)
        touchSession(session)
        await scrollToBottom()
        return
      }
      // 处理中只在状态变化时落盘：每 2 秒整表写 localStorage 并把会话顶到列表最前，既浪费又会打乱用户正在看的会话顺序。
      if (previousStatus !== task.status) touchSession(session)
      if (!await waitForNextImageTaskPoll()) return
    }
    if (!signal.aborted && !isSessionDiscarded(session)) {
      message.content = '生图任务耗时较长，已暂停自动查询；刷新页面后会继续查询结果。'
    }
  } finally {
    pollingImageTaskIds.delete(taskID)
  }
}

function shouldResumeImageTask(message: WebConsoleMessage): boolean {
  if (!message.imageTaskId || !message.imageRequest) return false
  if (!String(message.imageTaskId).startsWith('imgtask_')) return false
  if (message.status === 'pending' || message.status === 'running' || message.status === 'processing') return true
  return !message.images?.length || hasMissingCachedImage(message)
}

function hasMissingCachedImage(message: WebConsoleMessage): boolean {
  return Boolean(message.images?.some((image) => image.cacheKey && (!image.url || image.unavailable)))
}

function resumeImageTasksForSession(session: WebConsoleSession): void {
  for (const message of session.messages) {
    if (shouldResumeImageTask(message)) {
      void pollImageTask(session, message)
    }
  }
}

function resumeImageTasks(): void {
  for (const session of sessions.value) {
    resumeImageTasksForSession(session)
  }
}

function clearSubmitState(): void {
  prompt.value = ''
  errorMessage.value = ''
}

function imageLabel(message: WebConsoleMessage, index: number): string {
  const request = message.imageRequest
  if (!request) return `图片 ${index + 1}`
  const size = request.options.size || request.options.ratio || '默认尺寸'
  const quality = request.options.quality || '默认质量'
  return `${size} / ${quality}`
}

const MIME_EXTENSIONS: Record<string, string> = {
  'image/png': 'png',
  'image/jpeg': 'jpg',
  'image/webp': 'webp',
  'image/gif': 'gif',
  'image/svg+xml': 'svg',
}

function extensionFromMimeType(mimeType?: string): string {
  return MIME_EXTENSIONS[(mimeType || '').split(';')[0].trim().toLowerCase()] || ''
}

// 上游可能在请求 JPEG/SVG 时仍返回 PNG，文件扩展名优先以实际字节的 MIME 为准，其次才是请求参数。
function imageFileExtension(image: WebConsoleImage, request?: WebConsoleImageRequest, actualMimeType?: string): string {
  const fromActual = extensionFromMimeType(actualMimeType) || extensionFromMimeType(image.mimeType)
  if (fromActual) return fromActual
  const dataMatch = image.url.match(/^data:(image\/[^;,]+)/)
  if (dataMatch?.[1]) return extensionFromMimeType(dataMatch[1]) || dataMatch[1].slice('image/'.length)
  if (/^https?:\/\//i.test(image.url)) {
    try {
      // 只看路径部分：预签名 URL 的查询串里也可能带点号。
      const pathExtension = new URL(image.url).pathname.match(/\.([a-z0-9]+)$/i)?.[1]
      if (pathExtension) return pathExtension.toLowerCase()
    } catch {
      // 非法 URL 时继续使用请求参数推断。
    }
  }
  const format = request?.options.outputFormat || 'png'
  return format === 'jpeg' ? 'jpg' : format
}

function downloadFile(url: string, filename: string, openInNewTab = false): void {
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.rel = 'noopener noreferrer'
  // 跨域直链会忽略 download 属性；必须在新标签打开，否则会把当前页导航走并中断所有轮询。
  if (openInNewTab) link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  link.remove()
}

async function downloadImage(image: WebConsoleImage, message: WebConsoleMessage, index: number): Promise<void> {
  if (!image.url) {
    errorMessage.value = '本地图片缓存不可用，无法下载。'
    return
  }
  const filenameFor = (extension: string) => `sub2api-image-${new Date().toISOString().replace(/[:.]/g, '-')}-${index + 1}.${extension}`
  if (image.url.startsWith('data:')) {
    downloadFile(image.url, filenameFor(imageFileExtension(image, message.imageRequest)))
    return
  }

  try {
    const response = await fetch(image.url)
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    const blob = await response.blob()
    const objectUrl = URL.createObjectURL(blob)
    downloadFile(objectUrl, filenameFor(imageFileExtension(image, message.imageRequest, blob.type)))
    // 同步 revoke 会让部分浏览器（Safari/Firefox）取消尚未开始的下载。
    window.setTimeout(() => URL.revokeObjectURL(objectUrl), 30_000)
  } catch {
    downloadFile(image.url, filenameFor(imageFileExtension(image, message.imageRequest)), true)
  }
}

async function useImageAsReference(image: WebConsoleImage, message: WebConsoleMessage, index: number): Promise<void> {
  try {
    if (!image.url) throw new Error('本地图片缓存不可用，无法作为参考图。')
    let dataURL = image.url
    if (!dataURL.startsWith('data:image/')) {
      const response = await fetch(image.url)
      if (!response.ok) throw new Error(`HTTP ${response.status}`)
      dataURL = await fileToDataURL(await response.blob())
    }
    addReferenceImage({
      data_url: dataURL,
      name: `${imageLabel(message, index)}.${imageFileExtension(image, message.imageRequest)}`,
    })
  } catch (error) {
    errorMessage.value = webConsoleErrorMessage(error)
  }
}

async function regenerateImage(message: WebConsoleMessage): Promise<void> {
  if (submitting.value || !selectedKey.value || !message.imageRequest || isImageGenerationInProgress(message)) return
  errorMessage.value = ''
  submitting.value = true

  // 用消息所属会话，而不是 await 之后的“当前会话”：用户可能在等待期间切换了会话。
  const session = sessions.value.find((item) => item.messages.includes(message))
  if (!session) {
    submitting.value = false
    return
  }
  let taskSubmitStarted = false
  try {
    await ensureRecoverableImageEditPayload(message)
    const staleCacheKeys = (message.images || []).flatMap((image) => image.cacheKey ? [image.cacheKey] : [])
    message.content = pendingImageContent()
    replaceMessageImages(message, [])
    message.status = 'pending'
    message.imageTaskId = undefined
    message.imageTaskApiKeyId = undefined
    message.imageTaskEndpoint = undefined
    message.created_at = new Date().toISOString()
    taskSubmitStarted = true
    if (staleCacheKeys.length > 0) void deleteCachedImages(staleCacheKeys)
    await createImageTaskForMessage(session, message)
    await scrollToBottom()
  } catch (error) {
    errorMessage.value = webConsoleErrorMessage(error)
    if (taskSubmitStarted) markImageSubmitFailed(session, message, error)
  } finally {
    submitting.value = false
  }
}

// 任务没提交成功就没有 imgtask_ ID，不会被轮询；若仍保持 pending，界面会永久转圈且隐藏“重新生成”按钮。
function markImageSubmitFailed(session: WebConsoleSession, message: WebConsoleMessage, error: unknown): void {
  if (message.imageTaskId) return
  message.status = 'failed'
  message.content = failedImageContent(webConsoleErrorMessage(error))
  touchSession(session)
}

async function submit(): Promise<void> {
  if (!compatibleApiKeys.value.length) {
    errorMessage.value = keyCompatibilityMessage.value || '当前端点没有可用 API Key。'
    return
  }
  if (imageTaskMode.value === 'edit' && referenceImages.value.length === 0) {
    errorMessage.value = '编辑模式需要至少添加一张参考图。'
    return
  }
  if (!canSubmit.value || submitting.value || !selectedKey.value) return
  const edit = imageTaskMode.value === 'edit'
  const blocker = webConsoleImageRequestConflict(model.value, {
    mode: imageTaskMode.value,
    outputFormat: imageOutputFormat.value,
    count: imageCount.value,
    hasMask: edit && Boolean(maskImage.value),
    hasMarkup: edit && Boolean(markupImage.value),
  }) || (edit ? overlayDimensionMismatchMessage(maskImage.value, '蒙版') || overlayDimensionMismatchMessage(markupImage.value, '标注层') : '')
  if (blocker) {
    errorMessage.value = blocker
    return
  }
  const session = ensureSession()
  const input = prompt.value.trim()
  prompt.value = ''
  errorMessage.value = ''

  session.messages.push({
    id: createWebConsoleMessageId(),
    role: 'user',
    content: input,
    created_at: new Date().toISOString(),
  })
  touchSession(session, input)
  await scrollToBottom()

  submitting.value = true
  let assistantMessage: WebConsoleMessage | null = null
  try {
    const imageRequest = createImageRequest(input)
    const editPayload = currentImageEditPayload()
    assistantMessage = {
      id: createWebConsoleMessageId(),
      role: 'assistant',
      content: pendingImageContent(),
      images: [],
      imageRequest,
      status: 'pending',
      created_at: new Date().toISOString(),
    }
    if (imageRequest.mode === 'edit') {
      const cachedPayload = await cacheImageEditPayloadForStorage(session.id, assistantMessage.id, editPayload)
      assistantMessage.imageRequest = {
        ...imageRequest,
        referenceImages: cachedPayload.referenceImages,
        maskImage: cachedPayload.maskImage,
        markupImage: cachedPayload.markupImage,
      }
      pendingImageEditPayloads.set(assistantMessage.id, editPayload)
    }
    session.messages.push(assistantMessage)
    touchSession(session)
    await scrollToBottom()
    await createImageTaskForMessage(session, assistantMessage)
    clearSubmitState()
    touchSession(session)
    await scrollToBottom()
  } catch (error) {
    errorMessage.value = webConsoleErrorMessage(error)
    prompt.value = input
    if (assistantMessage && session.messages.includes(assistantMessage)) {
      markImageSubmitFailed(session, assistantMessage, error)
    }
  } finally {
    submitting.value = false
  }
}

async function loadApiKeys(): Promise<void> {
  const loadedKeys = new Map<number, ApiKey>()
  let page = 1
  while (true) {
    const response = await keysAPI.list(page, 100, { status: 'active' })
    for (const key of response.items || []) loadedKeys.set(key.id, key)
    const totalPages = Number(response.pages)
    if (!Number.isFinite(totalPages) || totalPages <= page || (response.items || []).length === 0) break
    page += 1
  }
  apiKeys.value = Array.from(loadedKeys.values())
  apiKeysLoaded.value = true
  syncSelectedKeyWithEndpoint()
}

function applyDefaultEndpoint(): void {
  const options = endpointOptions.value
  // 用户上次选择的端点优先，其次是管理员配置的默认端点。
  if (preferences.endpoint && options.some((item) => item.endpoint === preferences.endpoint)) {
    selectedEndpoint.value = preferences.endpoint
    return
  }
  const preferred = publicSettings.value?.web_console_default_endpoint?.trim()
  const resolvedPreferred = preferred && !isSiteEndpoint(preferred) ? preferred : SITE_ENDPOINT
  selectedEndpoint.value =
    (options.some((item) => item.endpoint === resolvedPreferred) ? resolvedPreferred : '') ||
    options[0]?.endpoint ||
    ''
}

function syncSelectedKeyWithEndpoint(): void {
  if (compatibleApiKeys.value.some((key) => key.id === selectedKeyId.value)) return
  const remembered = compatibleApiKeys.value.find((key) => key.id === preferences.apiKeyId)
  selectedKeyId.value = remembered?.id || compatibleApiKeys.value[0]?.id || 0
}

// 用所选 Key 的 /v1/models 收敛模型列表（已应用分组白名单），拿不到时回退完整目录，不阻断生图。
async function loadModelsForSelectedKey(): Promise<void> {
  modelListController?.abort()
  const key = selectedKey.value
  if (!key) {
    listedModelIDs.value = null
    return
  }
  const controller = new AbortController()
  modelListController = controller
  try {
    const ids = await asyncImageTasksAPI.listModels(requestEndpoint(selectedEndpoint.value), key.key, controller.signal)
    if (!controller.signal.aborted) listedModelIDs.value = ids
  } catch {
    if (!controller.signal.aborted) listedModelIDs.value = null
  }
}

function savePreferences(): void {
  saveWebConsolePreferences({
    endpoint: selectedEndpoint.value || undefined,
    apiKeyId: selectedKeyId.value || undefined,
    model: model.value || undefined,
  })
}

watch(endpointOptions, () => {
  if (!endpointOptions.value.some((item) => item.endpoint === selectedEndpoint.value)) {
    applyDefaultEndpoint()
  }
})

watch([selectedEndpoint, apiKeys], () => {
  syncSelectedKeyWithEndpoint()
})

watch(() => `${selectedEndpoint.value}\n${selectedKey.value?.id || 0}`, () => {
  void loadModelsForSelectedKey()
})

watch(modelOptions, (options) => {
  model.value = pickWebConsoleImageModel(options, model.value)
}, { immediate: true })

watch(model, (nextModel) => {
  const sanitized = sanitizeWebConsoleImageOptionsForModel(nextModel, {
    size: imageSize.value,
    quality: imageQuality.value,
    background: imageBackground.value,
    complexity: imageComplexity.value,
    outputFormat: imageOutputFormat.value,
    mode: imageTaskMode.value,
  })
  imageSize.value = sanitized.size
  imageQuality.value = sanitized.quality
  imageBackground.value = sanitized.background
  imageComplexity.value = sanitized.complexity
  imageOutputFormat.value = sanitized.outputFormat
}, { immediate: true })

// 背景或任务模式变化后，当前格式不再可选（透明背景下的 JPEG/GIF/SVG、编辑模式下的 SVG）时回落为 PNG。
watch(imageOutputFormatOptions, (options) => {
  if (!options.some((item) => item.value === imageOutputFormat.value)) imageOutputFormat.value = 'png'
})

watch(imageOutputFormat, () => {
  // SVG 只能 1 张，切到 SVG 时立即收敛张数，避免提交时才报错。
  clampImageCount()
})

// 显式尺寸与比例互斥，避免用户以为比例生效。
watch(imageSize, (size) => {
  if (size) imageRatio.value = ''
})

watch([selectedEndpoint, selectedKeyId, model], () => {
  if (apiKeysLoaded.value) savePreferences()
})

watch(currentSessionId, (sessionId) => {
  const session = sessions.value.find((item) => item.id === sessionId)
  if (session) {
    void restoreCachedImagesForSession(session)
    if (apiKeysLoaded.value) resumeImageTasksForSession(session)
  }
})

onMounted(async () => {
  sessions.value = loadWebConsoleSessions()
  if (sessions.value.length > 0) {
    currentSessionId.value = sessions.value[0].id
  } else {
    startSession()
  }
  if (!publicSettings.value) {
    await appStore.fetchPublicSettings()
  }
  applyDefaultEndpoint()
  await loadApiKeys()
  if (currentSession.value) {
    await restoreCachedImagesForSession(currentSession.value)
  }
  resumeImageTasks()
})

onBeforeUnmount(() => {
  imageTaskPollingController.abort()
  modelListController?.abort()
  revokeRuntimeImageObjectURLs()
})
</script>

<style scoped>
.web-console-control {
  @apply h-[42px];
}

.web-console-control :deep(.select-trigger) {
  @apply h-[42px];
}
</style>
