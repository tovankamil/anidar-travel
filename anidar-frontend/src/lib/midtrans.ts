const MIDTRANS_SNAP_URL = 'https://app.sandbox.midtrans.com/snap/snap.js';

export interface MidtransSnapResponse {
  snap_token: string;
  redirect_url?: string;
  client_key?: string;
  order_id?: string;
  amount?: number;
}

export interface MidtransSnapCallbacks {
  onSuccess?: () => void | Promise<void>;
  onPending?: () => void | Promise<void>;
  onError?: (err: unknown) => void;
}

declare global {
  interface Window {
    snap?: {
      hide?: () => void;
      pay: (
        snapToken: string,
        options?: {
          onSuccess?: (result?: unknown) => void;
          onPending?: (result?: unknown) => void;
          onError?: (result?: unknown) => void;
          onClose?: () => void;
        }
      ) => void;
    };
  }
}

function ensureMidtransScript(clientKey: string): Promise<void> {
  if (typeof document === 'undefined' || window.snap) {
    return Promise.resolve();
  }

  const existing = document.querySelector<HTMLScriptElement>(
    `script[src="${MIDTRANS_SNAP_URL}"]`
  );
  if (existing) {
    if (clientKey && !existing.getAttribute('data-client-key')) {
      existing.setAttribute('data-client-key', clientKey);
    }
    if (window.snap) {
      return Promise.resolve();
    }
    return new Promise((resolve) => {
      existing.addEventListener('load', () => resolve(), { once: true });
      existing.addEventListener('error', () => resolve(), { once: true });
    });
  }

  return new Promise((resolve) => {
    const script = document.createElement('script');
    script.src = MIDTRANS_SNAP_URL;
    if (clientKey) {
      script.setAttribute('data-client-key', clientKey);
    }
    script.async = true;
    script.onload = () => resolve();
    script.onerror = () => resolve();
    document.head.appendChild(script);
  });
}

export async function openMidtransSnap(
  snapToken: string,
  clientKey: string,
  redirectUrl?: string,
  callbacks?: MidtransSnapCallbacks
): Promise<void> {
  await ensureMidtransScript(clientKey);

  if (window.snap && typeof window.snap.pay === 'function') {
    const options = {
      onSuccess: () => {
        void callbacks?.onSuccess?.();
      },
      onPending: () => {
        void callbacks?.onPending?.();
      },
      onError: (err: unknown) => {
        callbacks?.onError?.(err);
      },
    };
    try {
      window.snap.hide?.();
    } catch {
      // Ignore if Snap popup is not currently open
    }
    try {
      window.snap.pay(snapToken, options);
    } catch {
      if (redirectUrl) {
        window.open(redirectUrl, '_blank', 'noopener,noreferrer');
      }
    }
    return;
  }

  if (redirectUrl) {
    window.open(redirectUrl, '_blank', 'noopener,noreferrer');
    return;
  }

  callbacks?.onError?.(new Error('Midtrans Snap tidak tersedia'));
}
