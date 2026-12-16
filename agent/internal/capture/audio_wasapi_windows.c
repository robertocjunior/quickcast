//go:build windows

#define COBJMACROS
#define CINTERFACE
#define WIN32_LEAN_AND_MEAN
#define _WIN32_WINNT 0x0A00

#include "audio_wasapi_windows.h"

#include <windows.h>
#include <initguid.h>
#include <objbase.h>
#include <mmreg.h>
#include <mmdeviceapi.h>
#include <audioclient.h>
#include <opus/opus.h>
#include <stdlib.h>
#include <string.h>

#ifndef AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM
#define AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM 0x80000000
#endif

#ifndef AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY
#define AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY 0x08000000
#endif

#ifndef AUDCLNT_E_DEVICE_INVALIDATED
#define AUDCLNT_E_DEVICE_INVALIDATED ((HRESULT)0x88890004L)
#endif

#define QC_SAMPLE_RATE 48000
#define QC_CHANNELS    2
#define QC_FRAME_SAMPLES 960 /* 20ms @ 48kHz */
#define QC_RING_FRAMES (QC_FRAME_SAMPLES * 16)

// Self-contained process loopback definitions matching Windows 10 21H2+ / Windows 11 SDK.
typedef enum qc_process_loopback_mode {
    QC_PROCESS_LOOPBACK_MODE_INCLUDE_TARGET_PROCESS_TREE = 0,
    QC_PROCESS_LOOPBACK_MODE_EXCLUDE_TARGET_PROCESS_TREE = 1
} qc_process_loopback_mode;

typedef struct qc_audioclient_process_loopback_params {
    DWORD TargetProcessId;
    qc_process_loopback_mode ProcessLoopbackMode;
} qc_audioclient_process_loopback_params;

typedef enum qc_audioclient_activation_type {
    QC_AUDIOCLIENT_ACTIVATION_TYPE_DEFAULT = 0,
    QC_AUDIOCLIENT_ACTIVATION_TYPE_PROCESS_LOOPBACK = 1
} qc_audioclient_activation_type;

typedef struct qc_audioclient_activation_params {
    qc_audioclient_activation_type ActivationType;
    union {
        qc_audioclient_process_loopback_params ProcessLoopbackParams;
    };
} qc_audioclient_activation_params;

static const GUID QC_IID_IUnknown =
    {0x00000000, 0x0000, 0x0000, {0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}};
static const GUID QC_IID_IAgileObject =
    {0x94EA2B94, 0xE9CC, 0x49E0, {0xC0, 0xFF, 0xEE, 0x64, 0xCA, 0x8F, 0x5B, 0x90}};
static const GUID QC_IID_IActivateAudioInterfaceCompletionHandler =
    {0x41D949AB, 0x9862, 0x444A, {0x80, 0xF6, 0xC2, 0x61, 0x33, 0x4D, 0xA5, 0xEB}};
static const GUID QC_IID_IAudioClient =
    {0x1CB9AD4C, 0xDBFA, 0x4C32, {0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}};
static const GUID QC_IID_IAudioCaptureClient =
    {0xC8ADBD64, 0xE71E, 0x48A0, {0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}};
static const GUID QC_CLSID_MMDeviceEnumerator =
    {0xBCDE0395, 0xE52F, 0x467C, {0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}};
static const GUID QC_IID_IMMDeviceEnumerator =
    {0xA95664D2, 0x9614, 0x4F35, {0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}};

typedef HRESULT (WINAPI *PFN_ActivateAudioInterfaceAsync)(
    LPCWSTR deviceInterfacePath,
    REFIID riid,
    PROPVARIANT* activationParams,
    IActivateAudioInterfaceCompletionHandler* completionHandler,
    IActivateAudioInterfaceAsyncOperation** activationOperation
);

typedef struct qc_activate_handler {
    const IActivateAudioInterfaceCompletionHandlerVtbl* lpVtbl;
    LONG ref_count;
    HANDLE done_event;
    HRESULT activate_hr;
    IAudioClient* audio_client;
} qc_activate_handler;

static HRESULT STDMETHODCALLTYPE handler_QueryInterface(
    IActivateAudioInterfaceCompletionHandler* This,
    REFIID riid,
    void** ppvObject
) {
    if (!ppvObject) return E_POINTER;
    if (IsEqualIID(riid, &QC_IID_IUnknown) ||
        IsEqualIID(riid, &QC_IID_IActivateAudioInterfaceCompletionHandler) ||
        IsEqualIID(riid, &QC_IID_IAgileObject)) {
        *ppvObject = This;
        This->lpVtbl->AddRef(This);
        return S_OK;
    }
    *ppvObject = NULL;
    return E_NOINTERFACE;
}

static ULONG STDMETHODCALLTYPE handler_AddRef(IActivateAudioInterfaceCompletionHandler* This) {
    qc_activate_handler* self = (qc_activate_handler*)This;
    return (ULONG)InterlockedIncrement(&self->ref_count);
}

static ULONG STDMETHODCALLTYPE handler_Release(IActivateAudioInterfaceCompletionHandler* This) {
    qc_activate_handler* self = (qc_activate_handler*)This;
    ULONG rc = (ULONG)InterlockedDecrement(&self->ref_count);
    if (rc == 0) {
        if (self->audio_client) {
            IAudioClient_Release(self->audio_client);
        }
        if (self->done_event) {
            CloseHandle(self->done_event);
        }
        free(self);
    }
    return rc;
}

static HRESULT STDMETHODCALLTYPE handler_ActivateCompleted(
    IActivateAudioInterfaceCompletionHandler* This,
    IActivateAudioInterfaceAsyncOperation* operation
) {
    qc_activate_handler* self = (qc_activate_handler*)This;
    HRESULT activate_hr = E_FAIL;
    IUnknown* punk = NULL;

    HRESULT hr = IActivateAudioInterfaceAsyncOperation_GetActivateResult(operation, &activate_hr, &punk);
    if (SUCCEEDED(hr) && SUCCEEDED(activate_hr) && punk != NULL) {
        IAudioClient* client = NULL;
        hr = IUnknown_QueryInterface(punk, &QC_IID_IAudioClient, (void**)&client);
        IUnknown_Release(punk);
        if (SUCCEEDED(hr)) {
            self->audio_client = client;
            self->activate_hr = S_OK;
        } else {
            self->activate_hr = hr;
        }
    } else {
        if (punk) IUnknown_Release(punk);
        self->activate_hr = FAILED(hr) ? hr : activate_hr;
    }

    if (self->done_event) {
        SetEvent(self->done_event);
    }
    return S_OK;
}

static const IActivateAudioInterfaceCompletionHandlerVtbl g_handler_vtbl = {
    handler_QueryInterface,
    handler_AddRef,
    handler_Release,
    handler_ActivateCompleted
};

static IAudioClient* activate_process_loopback_exclude(uint32_t exclude_pid) {
    HMODULE mmdev = LoadLibraryW(L"mmdevapi.dll");
    if (!mmdev) return NULL;

    PFN_ActivateAudioInterfaceAsync pfn =
        (PFN_ActivateAudioInterfaceAsync)GetProcAddress(mmdev, "ActivateAudioInterfaceAsync");
    if (!pfn) {
        FreeLibrary(mmdev);
        return NULL;
    }

    qc_activate_handler* handler = (qc_activate_handler*)calloc(1, sizeof(qc_activate_handler));
    if (!handler) {
        FreeLibrary(mmdev);
        return NULL;
    }
    handler->lpVtbl = &g_handler_vtbl;
    handler->ref_count = 1;
    handler->activate_hr = E_FAIL;
    handler->done_event = CreateEventW(NULL, FALSE, FALSE, NULL);
    if (!handler->done_event) {
        free(handler);
        FreeLibrary(mmdev);
        return NULL;
    }

    qc_audioclient_activation_params params;
    ZeroMemory(&params, sizeof(params));
    params.ActivationType = QC_AUDIOCLIENT_ACTIVATION_TYPE_PROCESS_LOOPBACK;
    params.ProcessLoopbackParams.TargetProcessId = (DWORD)exclude_pid;
    params.ProcessLoopbackParams.ProcessLoopbackMode =
        QC_PROCESS_LOOPBACK_MODE_EXCLUDE_TARGET_PROCESS_TREE;

    PROPVARIANT activate_params;
    ZeroMemory(&activate_params, sizeof(activate_params));
    activate_params.vt = VT_BLOB;
    activate_params.blob.cbSize = sizeof(params);
    activate_params.blob.pBlobData = (BYTE*)&params;

    IActivateAudioInterfaceAsyncOperation* async_op = NULL;
    HRESULT hr = pfn(
        L"VAD\\Process_Loopback",
        &QC_IID_IAudioClient,
        &activate_params,
        (IActivateAudioInterfaceCompletionHandler*)handler,
        &async_op
    );

    IAudioClient* result = NULL;
    if (SUCCEEDED(hr)) {
        DWORD wait_res = WaitForSingleObject(handler->done_event, 5000);
        if (wait_res == WAIT_OBJECT_0 && SUCCEEDED(handler->activate_hr) && handler->audio_client) {
            result = handler->audio_client;
            IAudioClient_AddRef(result);
        }
    }

    if (async_op) {
        IActivateAudioInterfaceAsyncOperation_Release(async_op);
    }
    handler_Release((IActivateAudioInterfaceCompletionHandler*)handler);
    FreeLibrary(mmdev);
    return result;
}

static IAudioClient* activate_default_render_loopback(void) {
    IMMDeviceEnumerator* enumerator = NULL;
    IMMDevice* device = NULL;
    IAudioClient* client = NULL;

    HRESULT hr = CoCreateInstance(
        &QC_CLSID_MMDeviceEnumerator,
        NULL,
        CLSCTX_ALL,
        &QC_IID_IMMDeviceEnumerator,
        (void**)&enumerator
    );
    if (FAILED(hr) || !enumerator) return NULL;

    hr = IMMDeviceEnumerator_GetDefaultAudioEndpoint(enumerator, eRender, eConsole, &device);
    if (SUCCEEDED(hr) && device) {
        hr = IMMDevice_Activate(device, &QC_IID_IAudioClient, CLSCTX_ALL, NULL, (void**)&client);
        IMMDevice_Release(device);
    }
    IMMDeviceEnumerator_Release(enumerator);
    return SUCCEEDED(hr) ? client : NULL;
}

struct qc_wasapi_ctx {
    IAudioClient* client;
    IAudioCaptureClient* capture;
    HANDLE sample_event;
    OpusEncoder* opus;
    int16_t ring[QC_RING_FRAMES * QC_CHANNELS];
    int ring_frames;
    int com_initialized;
};

static int init_audio_client(IAudioClient* client, HANDLE sample_event) {
    WAVEFORMATEX wfx;
    ZeroMemory(&wfx, sizeof(wfx));
    wfx.wFormatTag = WAVE_FORMAT_PCM;
    wfx.nChannels = QC_CHANNELS;
    wfx.nSamplesPerSec = QC_SAMPLE_RATE;
    wfx.wBitsPerSample = 16;
    wfx.nBlockAlign = (WORD)(wfx.nChannels * (wfx.wBitsPerSample / 8));
    wfx.nAvgBytesPerSec = wfx.nSamplesPerSec * wfx.nBlockAlign;

    DWORD flags = AUDCLNT_STREAMFLAGS_LOOPBACK |
                  AUDCLNT_STREAMFLAGS_EVENTCALLBACK |
                  AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM |
                  AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY;

    HRESULT hr = IAudioClient_Initialize(
        client,
        AUDCLNT_SHAREMODE_SHARED,
        flags,
        0,
        0,
        &wfx,
        NULL
    );
    if (FAILED(hr)) {
        // Retry without SRC_DEFAULT_QUALITY for maximum Windows 10 compatibility.
        flags = AUDCLNT_STREAMFLAGS_LOOPBACK |
                AUDCLNT_STREAMFLAGS_EVENTCALLBACK |
                AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM;
        hr = IAudioClient_Initialize(client, AUDCLNT_SHAREMODE_SHARED, flags, 0, 0, &wfx, NULL);
        if (FAILED(hr)) return -1;
    }

    hr = IAudioClient_SetEventHandle(client, sample_event);
    if (FAILED(hr)) return -1;

    return 0;
}

qc_wasapi_ctx* qc_wasapi_open(uint32_t exclude_pid, int* used_process_loopback) {
    if (used_process_loopback) *used_process_loopback = 0;

    qc_wasapi_ctx* ctx = (qc_wasapi_ctx*)calloc(1, sizeof(qc_wasapi_ctx));
    if (!ctx) return NULL;

    HRESULT com_hr = CoInitializeEx(NULL, COINIT_MULTITHREADED);
    if (SUCCEEDED(com_hr)) {
        ctx->com_initialized = 1;
    }

    ctx->sample_event = CreateEventW(NULL, FALSE, FALSE, NULL);
    if (!ctx->sample_event) {
        qc_wasapi_close(ctx);
        return NULL;
    }

    if (exclude_pid > 0) {
        IAudioClient* proc_client = activate_process_loopback_exclude(exclude_pid);
        if (proc_client) {
            if (init_audio_client(proc_client, ctx->sample_event) == 0) {
                ctx->client = proc_client;
                if (used_process_loopback) *used_process_loopback = 1;
            } else {
                IAudioClient_Release(proc_client);
            }
        }
    }

    if (!ctx->client) {
        IAudioClient* def_client = activate_default_render_loopback();
        if (!def_client || init_audio_client(def_client, ctx->sample_event) != 0) {
            if (def_client) IAudioClient_Release(def_client);
            qc_wasapi_close(ctx);
            return NULL;
        }
        ctx->client = def_client;
    }

    HRESULT hr = IAudioClient_GetService(ctx->client, &QC_IID_IAudioCaptureClient, (void**)&ctx->capture);
    if (FAILED(hr) || !ctx->capture) {
        qc_wasapi_close(ctx);
        return NULL;
    }

    int opus_err = 0;
    ctx->opus = opus_encoder_create(QC_SAMPLE_RATE, QC_CHANNELS, OPUS_APPLICATION_AUDIO, &opus_err);
    if (!ctx->opus || opus_err != OPUS_OK) {
        qc_wasapi_close(ctx);
        return NULL;
    }
    opus_encoder_ctl(ctx->opus, OPUS_SET_BITRATE(128000));
    opus_encoder_ctl(ctx->opus, OPUS_SET_INBAND_FEC(1));
    opus_encoder_ctl(ctx->opus, OPUS_SET_SIGNAL(OPUS_SIGNAL_MUSIC));

    hr = IAudioClient_Start(ctx->client);
    if (FAILED(hr)) {
        qc_wasapi_close(ctx);
        return NULL;
    }

    return ctx;
}

static void push_ring_frames(qc_wasapi_ctx* ctx, const int16_t* pcm, int num_frames, int silent) {
    if (num_frames <= 0) return;
    if (num_frames > QC_RING_FRAMES) {
        // Keep only the most recent frames to bound latency.
        if (!silent && pcm) {
            pcm += (size_t)(num_frames - QC_RING_FRAMES) * QC_CHANNELS;
        }
        num_frames = QC_RING_FRAMES;
    }
    if (ctx->ring_frames + num_frames > QC_RING_FRAMES) {
        int drop = (ctx->ring_frames + num_frames) - QC_RING_FRAMES;
        int keep = ctx->ring_frames - drop;
        if (keep > 0) {
            memmove(ctx->ring, ctx->ring + (size_t)drop * QC_CHANNELS, (size_t)keep * QC_CHANNELS * sizeof(int16_t));
        }
        ctx->ring_frames = keep > 0 ? keep : 0;
    }
    int16_t* dst = ctx->ring + (size_t)ctx->ring_frames * QC_CHANNELS;
    if (silent || !pcm) {
        memset(dst, 0, (size_t)num_frames * QC_CHANNELS * sizeof(int16_t));
    } else {
        memcpy(dst, pcm, (size_t)num_frames * QC_CHANNELS * sizeof(int16_t));
    }
    ctx->ring_frames += num_frames;
}

int qc_wasapi_read_opus_20ms(
    qc_wasapi_ctx* ctx,
    int muted,
    uint8_t* out_buf,
    int out_cap,
    int* out_len
) {
    if (!ctx || !ctx->capture || !ctx->opus || !out_buf || !out_len) {
        return QC_AUDIO_ERR;
    }
    *out_len = 0;

    DWORD start_tick = GetTickCount();
    while (ctx->ring_frames < QC_FRAME_SAMPLES) {
        UINT32 packet_frames = 0;
        HRESULT hr = IAudioCaptureClient_GetNextPacketSize(ctx->capture, &packet_frames);
        if (hr == AUDCLNT_E_DEVICE_INVALIDATED) {
            return QC_AUDIO_REINIT;
        }
        if (FAILED(hr)) {
            return QC_AUDIO_REINIT;
        }

        if (packet_frames == 0) {
            DWORD elapsed = GetTickCount() - start_tick;
            if (elapsed >= 20) {
                // Speakers are completely idle: emit a clean 20ms silent frame to keep WebRTC steady.
                int needed = QC_FRAME_SAMPLES - ctx->ring_frames;
                push_ring_frames(ctx, NULL, needed, 1);
                break;
            }
            DWORD wait_ms = 20 - elapsed;
            WaitForSingleObject(ctx->sample_event, wait_ms);
            continue;
        }

        BYTE* data = NULL;
        UINT32 num_frames = 0;
        DWORD flags = 0;
        hr = IAudioCaptureClient_GetBuffer(ctx->capture, &data, &num_frames, &flags, NULL, NULL);
        if (hr == AUDCLNT_E_DEVICE_INVALIDATED) {
            return QC_AUDIO_REINIT;
        }
        if (FAILED(hr)) {
            return QC_AUDIO_REINIT;
        }

        int silent = (flags & AUDCLNT_BUFFERFLAGS_SILENT) != 0;
        push_ring_frames(ctx, (const int16_t*)data, (int)num_frames, silent);
        IAudioCaptureClient_ReleaseBuffer(ctx->capture, num_frames);
    }

    int16_t frame_pcm[QC_FRAME_SAMPLES * QC_CHANNELS];
    if (muted) {
        memset(frame_pcm, 0, sizeof(frame_pcm));
    } else {
        memcpy(frame_pcm, ctx->ring, sizeof(frame_pcm));
    }

    int remain = ctx->ring_frames - QC_FRAME_SAMPLES;
    if (remain > 0) {
        memmove(ctx->ring, ctx->ring + (size_t)QC_FRAME_SAMPLES * QC_CHANNELS, (size_t)remain * QC_CHANNELS * sizeof(int16_t));
    }
    ctx->ring_frames = remain > 0 ? remain : 0;

    int encoded = opus_encode(ctx->opus, frame_pcm, QC_FRAME_SAMPLES, out_buf, out_cap);
    if (encoded < 0) {
        return QC_AUDIO_ERR;
    }
    *out_len = encoded;
    return QC_AUDIO_OK;
}

void qc_wasapi_close(qc_wasapi_ctx* ctx) {
    if (!ctx) return;
    if (ctx->client) {
        IAudioClient_Stop(ctx->client);
    }
    if (ctx->capture) {
        IAudioCaptureClient_Release(ctx->capture);
    }
    if (ctx->client) {
        IAudioClient_Release(ctx->client);
    }
    if (ctx->opus) {
        opus_encoder_destroy(ctx->opus);
    }
    if (ctx->sample_event) {
        CloseHandle(ctx->sample_event);
    }
    if (ctx->com_initialized) {
        CoUninitialize();
    }
    free(ctx);
}
