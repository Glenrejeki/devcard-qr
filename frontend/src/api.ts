import type { DevCard, HealthResponse, QRResponse } from './types';

async function request<T>(input: string, init?: RequestInit): Promise<T> {
  const res = await fetch(input, {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    ...init,
  });

  if (!res.ok) {
    let message = `Request failed (${res.status})`;
    try {
      const data = (await res.json()) as { error?: string };
      if (data.error) message = data.error;
    } catch {
      // ignore non-json error body
    }
    throw new Error(message);
  }

  return (await res.json()) as T;
}

export function fetchHealth(): Promise<HealthResponse> {
  return request<HealthResponse>('/api/health');
}

export async function fetchCards(params?: {
  q?: string;
  theme?: string;
}): Promise<DevCard[]> {
  const qs = new URLSearchParams();
  if (params?.q?.trim()) qs.set('q', params.q.trim());
  if (params?.theme && params.theme !== 'all') qs.set('theme', params.theme);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const res = await request<{ cards: DevCard[] }>(`/api/cards${suffix}`);
  return res.cards ?? [];
}

export function fetchCardById(id: string): Promise<DevCard> {
  return request<DevCard>(`/api/cards/${encodeURIComponent(id)}`);
}

export function createCard(card: DevCard): Promise<DevCard> {
  return request<DevCard>('/api/cards', {
    method: 'POST',
    body: JSON.stringify(card),
  });
}

export function updateCard(id: string, card: DevCard): Promise<DevCard> {
  return request<DevCard>(`/api/cards/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify(card),
  });
}

export function recordCardView(id: string): Promise<DevCard> {
  return request<DevCard>(`/api/cards/${encodeURIComponent(id)}/view`, {
    method: 'POST',
  });
}

export function deleteCard(id: string): Promise<{ deleted: string }> {
  return request<{ deleted: string }>(`/api/cards/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });
}

export function generateQR(payload: {
  data: string;
  size?: number;
  fg?: string;
  bg?: string;
}): Promise<QRResponse> {
  return request<QRResponse>('/api/qr', {
    method: 'POST',
    body: JSON.stringify({
      data: payload.data,
      size: payload.size ?? 320,
      fg: payload.fg ?? '#0f172a',
      bg: payload.bg ?? '#ffffff',
      format: 'base64',
    }),
  });
}

export async function downloadVCard(card: DevCard): Promise<void> {
  const res = await fetch('/api/vcard', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(card),
  });
  if (!res.ok) {
    throw new Error('Failed to generate vCard');
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  const slug = (card.name || 'devcard').toLowerCase().replace(/[^a-z0-9]+/g, '-');
  a.href = url;
  a.download = `${slug}.vcf`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}
