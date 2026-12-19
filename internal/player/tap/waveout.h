#ifndef UTUIMP_WAVEOUT_H
#define UTUIMP_WAVEOUT_H

// Include after Windows' waveOut declarations. WHDR_PREPARED tracks ownership,
// not whether waveOutWrite succeeded: a failed write still leaves a prepared
// header whose memory must not be freed or resized.
static inline MMRESULT utuimp_wave_unprepare(HWAVEOUT wave, WAVEHDR *header) {
    if (!(header->dwFlags & WHDR_PREPARED)) return MMSYSERR_NOERROR;
    MMRESULT result;
    while ((result = waveOutUnprepareHeader(wave, header, sizeof(*header))) == WAVERR_STILLPLAYING) {
        Sleep(1);
    }
    return result;
}

static inline MMRESULT utuimp_wave_write(HWAVEOUT wave, WAVEHDR *header) {
    MMRESULT result = waveOutPrepareHeader(wave, header, sizeof(*header));
    if (result != MMSYSERR_NOERROR) return result;
    result = waveOutWrite(wave, header, sizeof(*header));
    // The caller resets the device before retrying cleanup if the driver
    // still owns the buffer. Do not wait here while holding the device lock.
    if (result != MMSYSERR_NOERROR) waveOutUnprepareHeader(wave, header, sizeof(*header));
    return result;
}

#endif
