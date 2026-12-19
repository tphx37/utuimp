// Deterministic waveOut failure injection; no sound card or Windows needed.
#include <assert.h>
#include <stddef.h>
typedef unsigned MMRESULT;
typedef void *HWAVEOUT;
typedef struct { unsigned dwFlags; } WAVEHDR;
#define MMSYSERR_NOERROR 0
#define MMSYSERR_ERROR 1
#define WAVERR_STILLPLAYING 33
#define WHDR_PREPARED 2
static int prepare_fail, write_fail, busy, writes, releases, sleeps;
static MMRESULT waveOutPrepareHeader(HWAVEOUT w, WAVEHDR *h, size_t n) {
    (void)w; (void)n;
    assert(!(h->dwFlags & WHDR_PREPARED));
    if (prepare_fail) return MMSYSERR_ERROR;
    h->dwFlags |= WHDR_PREPARED;
    return MMSYSERR_NOERROR;
}
static MMRESULT waveOutWrite(HWAVEOUT w, WAVEHDR *h, size_t n) {
    (void)w; (void)n; ++writes;
    assert(h->dwFlags & WHDR_PREPARED);
    return write_fail ? MMSYSERR_ERROR : MMSYSERR_NOERROR;
}
static MMRESULT waveOutUnprepareHeader(HWAVEOUT w, WAVEHDR *h, size_t n) {
    (void)w; (void)n; ++releases;
    assert(h->dwFlags & WHDR_PREPARED);
    if (busy > 0) { --busy; return WAVERR_STILLPLAYING; }
    h->dwFlags &= ~WHDR_PREPARED;
    return MMSYSERR_NOERROR;
}
static void Sleep(unsigned ms) { assert(ms > 0); ++sleeps; }
#include "../waveout.h"
int main(void) {
    WAVEHDR h = {0};
    prepare_fail = 1;
    assert(utuimp_wave_write(NULL, &h) == MMSYSERR_ERROR);
    assert(writes == 0 && releases == 0 && h.dwFlags == 0);
    prepare_fail = 0; write_fail = 1;
    assert(utuimp_wave_write(NULL, &h) == MMSYSERR_ERROR);
    assert(writes == 1 && releases == 1 && h.dwFlags == 0);
    busy = 1;
    assert(utuimp_wave_write(NULL, &h) == MMSYSERR_ERROR);
    assert(sleeps == 0 && (h.dwFlags & WHDR_PREPARED));
    assert(utuimp_wave_unprepare(NULL, &h) == MMSYSERR_NOERROR);
    write_fail = 0;
    assert(utuimp_wave_write(NULL, &h) == MMSYSERR_NOERROR);
    assert(h.dwFlags & WHDR_PREPARED);
    busy = 2;
    assert(utuimp_wave_unprepare(NULL, &h) == MMSYSERR_NOERROR);
    assert(sleeps == 2 && h.dwFlags == 0);
    int before = releases;
    assert(utuimp_wave_unprepare(NULL, &h) == MMSYSERR_NOERROR);
    assert(releases == before);
    return 0;
}
