import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { VoiceDoaPage } from '../pages/doa/VoiceDoaPage';
import { DOA_MANASIK_LIST } from '../data/doaManasik';

describe('Voice Doa Ka\'bah & Offline Mode PWA', () => {
  beforeEach(() => {
    Object.defineProperty(window.navigator, 'onLine', {
      configurable: true,
      value: true,
    });

    // Mock HTMLMediaElement play/pause for jsdom
    vi.spyOn(HTMLMediaElement.prototype, 'play').mockImplementation(() =>
      Promise.resolve()
    );
    vi.spyOn(HTMLMediaElement.prototype, 'pause').mockImplementation(() => {});
  });

  it('renders manasik prayer list, Arabic text, translation, and toggles enlarged Arabic font', () => {
    render(
      <MemoryRouter>
        <VoiceDoaPage />
      </MemoryRouter>
    );

    // All 6 prayers appear in the playlist
    for (const item of DOA_MANASIK_LIST) {
      expect(screen.getAllByText(item.title).length).toBeGreaterThanOrEqual(1);
    }

    const arabicEl = screen.getByTestId('arabic-text');
    expect(arabicEl).toHaveTextContent(DOA_MANASIK_LIST[0].arabic);
    expect(screen.getByText(DOA_MANASIK_LIST[0].translation)).toBeInTheDocument();
    expect(arabicEl.className).toContain('text-2xl');

    // Toggle enlarge Arabic text for elderly
    const enlargeBtn = screen.getByRole('button', { name: /Perbesar Arab/i });
    fireEvent.click(enlargeBtn);
    expect(screen.getByRole('button', { name: /Huruf Lansia \(Aktif\)/i })).toBeInTheDocument();
    expect(screen.getByTestId('arabic-text').className).toContain('text-4xl');
  });

  it('increments Thawaf counter from 0 to 7 and resets back to 0', () => {
    render(
      <MemoryRouter>
        <VoiceDoaPage />
      </MemoryRouter>
    );

    const counterValue = screen.getByTestId('tasbih-counter-value');
    const incrementBtn = screen.getByRole('button', { name: /\+1 Putaran/i });
    const resetBtn = screen.getByRole('button', { name: /Reset/i });

    expect(counterValue).toHaveTextContent('0 / 7');

    for (let i = 1; i <= 7; i++) {
      fireEvent.click(incrementBtn);
      expect(counterValue).toHaveTextContent(`${i} / 7`);
    }

    expect(screen.getByText('Selesai 7x')).toBeInTheDocument();
    expect(incrementBtn).toBeDisabled();

    fireEvent.click(resetBtn);
    expect(counterValue).toHaveTextContent('0 / 7');
    expect(incrementBtn).not.toBeDisabled();
  });

  it('prepares offline audio cache and reacts to navigator.onLine = false', async () => {
    const mockAdd = vi.fn().mockResolvedValue(undefined);
    const mockOpen = vi.fn().mockResolvedValue({ add: mockAdd });
    Object.defineProperty(window, 'caches', {
      configurable: true,
      value: { open: mockOpen },
    });

    render(
      <MemoryRouter>
        <VoiceDoaPage />
      </MemoryRouter>
    );

    expect(screen.getByTestId('connection-status')).toHaveTextContent('Online');

    // Click prepare offline button
    const prepareBtn = screen.getByRole('button', {
      name: /Unduh & Siapkan Mode Offline/i,
    });
    fireEvent.click(prepareBtn);

    await waitFor(() => {
      expect(mockOpen).toHaveBeenCalledWith('anidar-doa-offline-v1');
      expect(
        screen.getByText(/Siap Diputar Tanpa Internet di Ka'bah/i)
      ).toBeInTheDocument();
    });

    // Simulate going offline
    Object.defineProperty(window.navigator, 'onLine', {
      configurable: true,
      value: false,
    });
    fireEvent(window, new Event('offline'));

    expect(screen.getByTestId('connection-status')).toHaveTextContent(
      'Offline Mode Aktif'
    );
  });

  it('toggles audio player Play and Pause state and switches prayer track', async () => {
    render(
      <MemoryRouter>
        <VoiceDoaPage />
      </MemoryRouter>
    );

    const playToggle = screen.getByTestId('audio-play-toggle');
    expect(playToggle).toHaveTextContent('Putar Doa');

    fireEvent.click(playToggle);
    await waitFor(() => {
      expect(playToggle).toHaveTextContent('Jeda Doa');
    });

    fireEvent.click(playToggle);
    expect(playToggle).toHaveTextContent('Putar Doa');

    // Switch to Doa Thawaf
    fireEvent.click(screen.getByText(DOA_MANASIK_LIST[2].title));
    expect(screen.getByTestId('arabic-text')).toHaveTextContent(
      DOA_MANASIK_LIST[2].arabic
    );
  });
});
