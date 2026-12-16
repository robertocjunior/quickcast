#ifndef QC_VIDEO_X264_WINDOWS_H
#define QC_VIDEO_X264_WINDOWS_H

#include <stdint.h>

typedef struct qc_x264_ctx qc_x264_ctx;

qc_x264_ctx* qc_x264_open(int out_w, int out_h, int fps, int bitrate_kbps);
int qc_x264_encode_bgra(
    qc_x264_ctx* ctx,
    const uint8_t* bgra,
    int src_w,
    int src_h,
    int force_keyframe,
    uint8_t** out_data,
    int* out_size
);
void qc_x264_close(qc_x264_ctx* ctx);

#endif
