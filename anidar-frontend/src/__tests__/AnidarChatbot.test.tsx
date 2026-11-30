import { describe, it, expect, beforeEach, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { AnidarChatbot } from '../components/AnidarChatbot';
import { api } from '../lib/api';
import { useLangStore } from '../store/langStore';

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      post: vi.fn().mockRejectedValue(new Error('offline fallback in unit test')),
    },
  };
});

const mockedApi = vi.mocked(api, true);

describe('AnidarChatbot Widget & WhatsApp Handoff', () => {
  beforeEach(() => {
    localStorage.clear();
    useLangStore.setState({ locale: 'id' });
  });

  it('answers in-scope Anidar Umroh/Haji questions without WhatsApp redirect', async () => {
    render(<AnidarChatbot />);

    fireEvent.click(screen.getByRole('button', { name: 'Asisten Anidar Haji & Umroh' }));

    const input = screen.getByPlaceholderText('Tulis pertanyaan Haji / Umroh...');
    fireEvent.change(input, { target: { value: 'Berapa DP Umroh?' } });
    fireEvent.submit(input.closest('form')!);

    expect(await screen.findByText(/DP Umroh Anidar sebesar Rp 1\.000\.000/i)).toBeInTheDocument();
    expect(screen.getByText(/5-Pos Zero-Deficit/i)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /Lanjut ke WhatsApp/i })).not.toBeInTheDocument();
  });

  it('renders WhatsApp handoff link with encoded query for out-of-scope questions', async () => {
    render(<AnidarChatbot />);

    fireEvent.click(screen.getByRole('button', { name: 'Asisten Anidar Haji & Umroh' }));

    const outOfScopeQuery = 'Bagaimana cara membuat nasi goreng?';
    const input = screen.getByPlaceholderText('Tulis pertanyaan Haji / Umroh...');
    fireEvent.change(input, { target: { value: outOfScopeQuery } });
    fireEvent.submit(input.closest('form')!);

    const waLink = await screen.findByRole('link', { name: /Lanjut ke WhatsApp/i });
    expect(waLink).toBeInTheDocument();
    const href = waLink.getAttribute('href') ?? '';
    expect(href).toContain('https://wa.me/6282292301999?text=');
    expect(href).toContain(encodeURIComponent(outOfScopeQuery));
  });

  it('shows animated loading indicator while waiting for RAG response and hides it after reply', async () => {
    let resolvePost!: (value: unknown) => void;
    mockedApi.post.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolvePost = resolve;
        }) as ReturnType<typeof mockedApi.post>
    );

    render(<AnidarChatbot />);
    fireEvent.click(screen.getByRole('button', { name: 'Asisten Anidar Haji & Umroh' }));

    const input = screen.getByPlaceholderText('Tulis pertanyaan Haji / Umroh...');
    fireEvent.change(input, { target: { value: 'Berapa sisa kursi VIP Ramadhan?' } });
    fireEvent.submit(input.closest('form')!);

    expect(await screen.findByTestId('chatbot-loading-indicator')).toBeInTheDocument();
    expect(screen.getByText('Mencari jawaban...')).toBeInTheDocument();

    resolvePost({
      data: {
        success: true,
        data: {
          reply: 'Paket Umroh VIP Ramadhan tersedia 30/30 kursi dengan harga Rp 45.000.000.',
          redirect_whatsapp: false,
        },
      },
    });

    expect(await screen.findByText(/30\/30 kursi/i)).toBeInTheDocument();
    expect(screen.queryByTestId('chatbot-loading-indicator')).not.toBeInTheDocument();
  });
});
