#ifndef QC_AUDIO_WASAPI_WINDOWS_H
#define QC_AUDIO_WASAPI_WINDOWS_H

#include <stdint.h>

#define QC_AUDIO_OK      0
#define QC_AUDIO_REINIT  1
#define QC_AUDIO_ERR    -1

typedef struct qc_wasapi_ctx qc_wasapi_ctx;

// Opens WASAPI loopback + Opus encoder (48kHz stereo, 20ms frames).
// If exclude_pid > 0, uses Windows 10/11 VAD\Process_Loopback with
// PROCESS_LOOPBACK_MODE_EXCLUDE_TARGET_PROCESS_TREE to exclude that process tree
// (e.g. Discord.exe). Falls back to default render loopback if unavailable.
// Sets *used_process_loopback = 1 if process-tree exclusion is active, else 0.
qc_wasapi_ctx* qc_wasapi_open(uint32_t exclude_pid, int* used_process_loopback);

// Reads and encodes one 20ms (960 samples/channel) stereo Opus packet.
// Returns QC_AUDIO_OK (0) with *out_len > 0, QC_AUDIO_REINIT (1) if device
// invalidated, or QC_AUDIO_ERR (-1) on fatal error.
int qc_wasapi_read_opus_20ms(
    qc_wasapi_ctx* ctx,
    int muted,
    uint8_t* out_buf,
    int out_cap,
    int* out_len
);

void qc_wasapi_close(qc_wasapi_ctx* ctx);

#endif
