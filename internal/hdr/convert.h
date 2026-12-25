#ifndef GOPLAY_HDR_CONVERT_H
#define GOPLAY_HDR_CONVERT_H

#define GOPLAY_HDR_FORMAT 0x8059 // GL_RGB10_A2

typedef struct goplay_hdr goplay_hdr;
typedef void* (*goplay_hdr_getproc)(void* ctx, const char* name);

// goplay_hdr_new returns NULL, and a static message in err, on failure.
goplay_hdr* goplay_hdr_new(goplay_hdr_getproc get, void* ctx, const char** err);
// goplay_hdr_framebuffer returns 0 on failure.
unsigned goplay_hdr_framebuffer(goplay_hdr* c, int w, int h);
void goplay_hdr_draw(goplay_hdr* c, unsigned fbo, float scale);
void goplay_hdr_free(goplay_hdr* c);

#endif
