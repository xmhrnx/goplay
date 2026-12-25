#include "convert.h"

#include <stddef.h>
#include <stdlib.h>
#include <string.h>

// The few OpenGL names needed, rather than a header each platform keeps
// somewhere else.
#define GL_TRIANGLES 0x0004
#define GL_DEPTH_TEST 0x0B71
#define GL_STENCIL_TEST 0x0B90
#define GL_CULL_FACE 0x0B44
#define GL_BLEND 0x0BE2
#define GL_SCISSOR_TEST 0x0C11
#define GL_TEXTURE_2D 0x0DE1
#define GL_UNSIGNED_INT_2_10_10_10_REV 0x8368
#define GL_RGBA 0x1908
#define GL_VERSION 0x1F02
#define GL_NEAREST 0x2600
#define GL_TEXTURE_MAG_FILTER 0x2800
#define GL_TEXTURE_MIN_FILTER 0x2801
#define GL_TEXTURE0 0x84C0
#define GL_FRAGMENT_SHADER 0x8B30
#define GL_VERTEX_SHADER 0x8B31
#define GL_LINK_STATUS 0x8B82
#define GL_FRAMEBUFFER_COMPLETE 0x8CD5
#define GL_COLOR_ATTACHMENT0 0x8CE0
#define GL_FRAMEBUFFER 0x8D40

#ifdef _WIN32
#define GLAPI __stdcall
#else
#define GLAPI
#endif

#define FUNCTIONS(X) \
	X(const unsigned char*, GetString, (unsigned)) \
	X(void, Disable, (unsigned)) \
	X(void, Viewport, (int, int, int, int)) \
	X(void, DrawArrays, (unsigned, int, int)) \
	X(void, ActiveTexture, (unsigned)) \
	X(void, GenTextures, (int, unsigned*)) \
	X(void, DeleteTextures, (int, const unsigned*)) \
	X(void, BindTexture, (unsigned, unsigned)) \
	X(void, TexParameteri, (unsigned, unsigned, int)) \
	X(void, TexImage2D, (unsigned, int, int, int, int, int, unsigned, unsigned, const void*)) \
	X(void, GenFramebuffers, (int, unsigned*)) \
	X(void, DeleteFramebuffers, (int, const unsigned*)) \
	X(void, BindFramebuffer, (unsigned, unsigned)) \
	X(void, FramebufferTexture2D, (unsigned, unsigned, unsigned, unsigned, int)) \
	X(unsigned, CheckFramebufferStatus, (unsigned)) \
	X(void, GenVertexArrays, (int, unsigned*)) \
	X(void, DeleteVertexArrays, (int, const unsigned*)) \
	X(void, BindVertexArray, (unsigned)) \
	X(unsigned, CreateShader, (unsigned)) \
	X(void, ShaderSource, (unsigned, int, const char* const*, const int*)) \
	X(void, CompileShader, (unsigned)) \
	X(void, DeleteShader, (unsigned)) \
	X(unsigned, CreateProgram, (void)) \
	X(void, AttachShader, (unsigned, unsigned)) \
	X(void, LinkProgram, (unsigned)) \
	X(void, GetProgramiv, (unsigned, unsigned, int*)) \
	X(void, DeleteProgram, (unsigned)) \
	X(void, UseProgram, (unsigned)) \
	X(int, GetUniformLocation, (unsigned, const char*)) \
	X(void, Uniform1i, (int, int)) \
	X(void, Uniform1f, (int, float))

struct goplay_hdr {
#define FIELD(ret, name, args) ret(GLAPI* name) args;
	FUNCTIONS(FIELD)
#undef FIELD
	unsigned program, vao, texture, fbo;
	int scale;
	int w, h;
};

// One triangle over the whole target.
static const char vertex[] =
	"void main() {\n"
	"	vec2 p = vec2(float((gl_VertexID & 1) << 2), float((gl_VertexID & 2) << 1));\n"
	"	gl_Position = vec4(p - 1.0, 0.0, 1.0);\n"
	"}\n";

// SMPTE ST 2084's curve to cd/m², then BT.2020 to BT.709 as in BT.2087.
// Colors outside BT.709 come out negative, which the surface takes.
static const char fragment[] =
	"uniform sampler2D picture;\n"
	"uniform float scale;\n"
	"out vec4 color;\n"
	"void main() {\n"
	"	vec3 e = pow(texelFetch(picture, ivec2(gl_FragCoord.xy), 0).rgb, vec3(1.0 / 78.84375));\n"
	"	vec3 l = max(e - 0.8359375, 0.0) / (18.8515625 - 18.6875 * e);\n"
	"	l = 10000.0 * pow(l, vec3(1.0 / 0.1593017578125));\n"
	"	color = vec4(scale * vec3(\n"
	"		dot(l, vec3( 1.660491, -0.587641, -0.072850)),\n"
	"		dot(l, vec3(-0.124550,  1.132900, -0.008349)),\n"
	"		dot(l, vec3(-0.018151, -0.100579,  1.118730))), 1.0);\n"
	"}\n";

static unsigned shader(goplay_hdr* c, unsigned kind, const char* header, const char* source) {
	unsigned s = c->CreateShader(kind);
	const char* parts[] = {header, source};
	c->ShaderSource(s, 2, parts, NULL);
	c->CompileShader(s);
	return s;
}

goplay_hdr* goplay_hdr_new(goplay_hdr_getproc get, void* ctx, const char** err) {
	goplay_hdr* c = calloc(1, sizeof *c);
	if (c == NULL) {
		*err = "out of memory";
		return NULL;
	}
#define LOAD(ret, name, args) \
	if ((c->name = (ret(GLAPI*) args)get(ctx, "gl" #name)) == NULL) { \
		*err = "OpenGL has no gl" #name; \
		free(c); \
		return NULL; \
	}
	FUNCTIONS(LOAD)
#undef LOAD
	const char* version = (const char*)c->GetString(GL_VERSION);
	const char* header = "#version 150\n";
	if (version != NULL && strncmp(version, "OpenGL ES", 9) == 0) {
		header = "#version 300 es\nprecision highp float;\nprecision highp int;\nprecision highp sampler2D;\n";
	}
	unsigned v = shader(c, GL_VERTEX_SHADER, header, vertex);
	unsigned f = shader(c, GL_FRAGMENT_SHADER, header, fragment);
	c->program = c->CreateProgram();
	c->AttachShader(c->program, v);
	c->AttachShader(c->program, f);
	c->LinkProgram(c->program);
	c->DeleteShader(v);
	c->DeleteShader(f);
	int linked = 0;
	c->GetProgramiv(c->program, GL_LINK_STATUS, &linked);
	if (!linked) {
		*err = "the graphics driver rejected the conversion shader";
		c->DeleteProgram(c->program);
		free(c);
		return NULL;
	}
	c->scale = c->GetUniformLocation(c->program, "scale");
	c->UseProgram(c->program);
	c->Uniform1i(c->GetUniformLocation(c->program, "picture"), 0);
	c->UseProgram(0);
	c->GenVertexArrays(1, &c->vao);
	c->GenTextures(1, &c->texture);
	c->GenFramebuffers(1, &c->fbo);
	return c;
}

unsigned goplay_hdr_framebuffer(goplay_hdr* c, int w, int h) {
	if (c->w == w && c->h == h) {
		return c->fbo;
	}
	c->ActiveTexture(GL_TEXTURE0);
	c->BindTexture(GL_TEXTURE_2D, c->texture);
	c->TexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MIN_FILTER, GL_NEAREST);
	c->TexParameteri(GL_TEXTURE_2D, GL_TEXTURE_MAG_FILTER, GL_NEAREST);
	c->TexImage2D(GL_TEXTURE_2D, 0, GOPLAY_HDR_FORMAT, w, h, 0, GL_RGBA, GL_UNSIGNED_INT_2_10_10_10_REV, NULL);
	c->BindTexture(GL_TEXTURE_2D, 0);
	c->BindFramebuffer(GL_FRAMEBUFFER, c->fbo);
	c->FramebufferTexture2D(GL_FRAMEBUFFER, GL_COLOR_ATTACHMENT0, GL_TEXTURE_2D, c->texture, 0);
	unsigned status = c->CheckFramebufferStatus(GL_FRAMEBUFFER);
	c->BindFramebuffer(GL_FRAMEBUFFER, 0);
	if (status != GL_FRAMEBUFFER_COMPLETE) {
		c->w = c->h = 0;
		return 0;
	}
	c->w = w;
	c->h = h;
	return c->fbo;
}

void goplay_hdr_draw(goplay_hdr* c, unsigned fbo, float scale) {
	const unsigned off[] = {GL_BLEND, GL_SCISSOR_TEST, GL_DEPTH_TEST, GL_STENCIL_TEST, GL_CULL_FACE};
	for (size_t i = 0; i < sizeof off / sizeof off[0]; i++) {
		c->Disable(off[i]);
	}
	c->BindFramebuffer(GL_FRAMEBUFFER, fbo);
	c->Viewport(0, 0, c->w, c->h);
	c->UseProgram(c->program);
	c->Uniform1f(c->scale, scale);
	c->ActiveTexture(GL_TEXTURE0);
	c->BindTexture(GL_TEXTURE_2D, c->texture);
	c->BindVertexArray(c->vao);
	c->DrawArrays(GL_TRIANGLES, 0, 3);
	// mpv expects OpenGL's defaults.
	c->BindVertexArray(0);
	c->BindTexture(GL_TEXTURE_2D, 0);
	c->UseProgram(0);
}

void goplay_hdr_free(goplay_hdr* c) {
	c->DeleteFramebuffers(1, &c->fbo);
	c->DeleteTextures(1, &c->texture);
	c->DeleteVertexArrays(1, &c->vao);
	c->DeleteProgram(c->program);
	free(c);
}
