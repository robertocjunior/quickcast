//go:build windows

#include "video_x264_windows.h"

#include <stdlib.h>
#include <string.h>
#include <x264.h>

struct qc_x264_ctx {
    x264_t* enc;
    x264_picture_t pic_in;
    int out_w;
    int out_h;
    int64_t pts;
    uint8_t* out_buf;
    int out_cap;
};

static inline uint8_t clamp_u8(int v) {
    if (v < 0) return 0;
    if (v > 255) return 255;
    return (uint8_t)v;
}

static void bgra_to_i420(
    const uint8_t* bgra,
    int src_w,
    int src_h,
    uint8_t* dst_y, int stride_y,
    uint8_t* dst_u, int stride_u,
    uint8_t* dst_v, int stride_v,
    int out_w,
    int out_h
) {
    for (int y = 0; y < out_h; y++) {
        int sy = (int)((int64_t)y * src_h / out_h);
        if (sy >= src_h) sy = src_h - 1;
        const uint8_t* row = bgra + (size_t)sy * (size_t)src_w * 4;
        uint8_t* y_row = dst_y + (size_t)y * (size_t)stride_y;

        for (int x = 0; x < out_w; x++) {
            int sx = (int)((int64_t)x * src_w / out_w);
            if (sx >= src_w) sx = src_w - 1;
            const uint8_t* px = row + (size_t)sx * 4;
            int b = px[0];
            int g = px[1];
            int r = px[2];
            y_row[x] = clamp_u8(((66 * r + 129 * g + 25 * b + 128) >> 8) + 16);
        }
    }

    int half_w = out_w / 2;
    int half_h = out_h / 2;
    for (int cy = 0; cy < half_h; cy++) {
        int sy0 = (int)((int64_t)(cy * 2) * src_h / out_h);
        int sy1 = (int)((int64_t)(cy * 2 + 1) * src_h / out_h);
        if (sy0 >= src_h) sy0 = src_h - 1;
        if (sy1 >= src_h) sy1 = src_h - 1;
        const uint8_t* row0 = bgra + (size_t)sy0 * (size_t)src_w * 4;
        const uint8_t* row1 = bgra + (size_t)sy1 * (size_t)src_w * 4;
        uint8_t* u_row = dst_u + (size_t)cy * (size_t)stride_u;
        uint8_t* v_row = dst_v + (size_t)cy * (size_t)stride_v;

        for (int cx = 0; cx < half_w; cx++) {
            int sx0 = (int)((int64_t)(cx * 2) * src_w / out_w);
            int sx1 = (int)((int64_t)(cx * 2 + 1) * src_w / out_w);
            if (sx0 >= src_w) sx0 = src_w - 1;
            if (sx1 >= src_w) sx1 = src_w - 1;

            const uint8_t* p00 = row0 + (size_t)sx0 * 4;
            const uint8_t* p01 = row0 + (size_t)sx1 * 4;
            const uint8_t* p10 = row1 + (size_t)sx0 * 4;
            const uint8_t* p11 = row1 + (size_t)sx1 * 4;

            int b = (p00[0] + p01[0] + p10[0] + p11[0] + 2) >> 2;
            int g = (p00[1] + p01[1] + p10[1] + p11[1] + 2) >> 2;
            int r = (p00[2] + p01[2] + p10[2] + p11[2] + 2) >> 2;

            u_row[cx] = clamp_u8(((-38 * r - 74 * g + 112 * b + 128) >> 8) + 128);
            v_row[cx] = clamp_u8(((112 * r - 94 * g - 18 * b + 128) >> 8) + 128);
        }
    }
}

qc_x264_ctx* qc_x264_open(int out_w, int out_h, int fps, int bitrate_kbps) {
    qc_x264_ctx* ctx = (qc_x264_ctx*)calloc(1, sizeof(qc_x264_ctx));
    if (!ctx) return NULL;

    x264_param_t param;
    if (x264_param_default_preset(&param, "ultrafast", "zerolatency") < 0) {
        free(ctx);
        return NULL;
    }

    param.i_csp = X264_CSP_I420;
    param.i_width = out_w;
    param.i_height = out_h;
    param.i_fps_num = (uint32_t)fps;
    param.i_fps_den = 1;
    param.i_keyint_max = fps * 2;
    param.i_keyint_min = fps;
    param.b_intra_refresh = 0;
    param.b_repeat_headers = 1;
    param.b_annexb = 1;
    param.i_log_level = X264_LOG_NONE;
    param.i_threads = 4;
    param.b_sliced_threads = 1;

    param.rc.i_rc_method = X264_RC_ABR;
    param.rc.i_bitrate = bitrate_kbps;
    param.rc.i_vbv_max_bitrate = (bitrate_kbps * 12) / 10;
    param.rc.i_vbv_buffer_size = bitrate_kbps / 2;

    if (x264_param_apply_profile(&param, "baseline") < 0) {
        free(ctx);
        return NULL;
    }

    if (x264_picture_alloc(&ctx->pic_in, X264_CSP_I420, out_w, out_h) < 0) {
        free(ctx);
        return NULL;
    }

    ctx->enc = x264_encoder_open(&param);
    if (!ctx->enc) {
        x264_picture_clean(&ctx->pic_in);
        free(ctx);
        return NULL;
    }

    ctx->out_w = out_w;
    ctx->out_h = out_h;
    ctx->pts = 0;
    return ctx;
}

int qc_x264_encode_bgra(
    qc_x264_ctx* ctx,
    const uint8_t* bgra,
    int src_w,
    int src_h,
    int force_keyframe,
    uint8_t** out_data,
    int* out_size
) {
    if (!ctx || !ctx->enc || !bgra || !out_data || !out_size) return -1;

    bgra_to_i420(
        bgra, src_w, src_h,
        ctx->pic_in.img.plane[0], ctx->pic_in.img.i_stride[0],
        ctx->pic_in.img.plane[1], ctx->pic_in.img.i_stride[1],
        ctx->pic_in.img.plane[2], ctx->pic_in.img.i_stride[2],
        ctx->out_w, ctx->out_h
    );

    ctx->pic_in.i_pts = ctx->pts++;
    ctx->pic_in.i_type = force_keyframe ? X264_TYPE_IDR : X264_TYPE_AUTO;

    x264_nal_t* nals = NULL;
    int num_nals = 0;
    x264_picture_t pic_out;
    int frame_size = x264_encoder_encode(ctx->enc, &nals, &num_nals, &ctx->pic_in, &pic_out);
    if (frame_size < 0) {
        return -1;
    }
    if (frame_size == 0 || num_nals == 0) {
        *out_data = NULL;
        *out_size = 0;
        return 0;
    }

    int total = 0;
    for (int i = 0; i < num_nals; i++) {
        total += nals[i].i_payload;
    }
    if (total > ctx->out_cap) {
        int next_cap = total + 65536;
        uint8_t* next_buf = (uint8_t*)realloc(ctx->out_buf, (size_t)next_cap);
        if (!next_buf) return -1;
        ctx->out_buf = next_buf;
        ctx->out_cap = next_cap;
    }

    int offset = 0;
    for (int i = 0; i < num_nals; i++) {
        memcpy(ctx->out_buf + offset, nals[i].p_payload, (size_t)nals[i].i_payload);
        offset += nals[i].i_payload;
    }

    *out_data = ctx->out_buf;
    *out_size = total;
    return 0;
}

void qc_x264_close(qc_x264_ctx* ctx) {
    if (!ctx) return;
    if (ctx->enc) {
        x264_encoder_close(ctx->enc);
    }
    x264_picture_clean(&ctx->pic_in);
    free(ctx->out_buf);
    free(ctx);
}
