#pragma once

#include <stdint.h>

void *vz_dik_create_asif(const char *path, int64_t block_count, int32_t block_size, char **error, int32_t *error_kind);
void *vz_dik_create_raw(const char *path, int64_t block_count, char **error, int32_t *error_kind);
void *vz_dik_open(const char *path, int32_t mode, char **error, int32_t *error_kind);
void vz_dik_release(void *image);

int64_t vz_dik_block_count(void *image);
int32_t vz_dik_block_size(void *image);
int64_t vz_dik_logical_size(void *image);
int32_t vz_dik_format(void *image);
int32_t vz_dik_open_mode(void *image);
char *vz_dik_path(void *image);
int32_t vz_dik_layer_type(void *image);
char *vz_dik_layer_uuid(void *image);
char *vz_dik_parent_uuid(void *image);
int64_t vz_dik_layer_count(void *image);
void *vz_dik_layer_at(void *image, int64_t index);

void *vz_dik_append_asif_layer(void *image, const char *path, int32_t layer_type, int64_t block_count, char **error,
                               int32_t *error_kind);
void *vz_dik_append_image(void *image, void *layer, char **error, int32_t *error_kind);
int32_t vz_dik_truncate(void *image, int64_t block_count, char **error, int32_t *error_kind);

void *vz_dik_new_storage_attachment(void *image, int32_t caching_mode, int32_t synchronization_mode, char **error,
                                    int32_t *error_kind);
