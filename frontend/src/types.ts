export type CardTheme = 'midnight' | 'cyber' | 'emerald' | 'paper';
export type QRMode = 'url' | 'vcard';

export interface DevCard {
  id?: string;
  name: string;
  role: string;
  company: string;
  bio: string;
  location: string;
  email: string;
  github: string;
  website: string;
  linkedin: string;
  avatarUrl: string;
  skills: string[];
  theme: CardTheme;
  qrMode: QRMode;
  qrTarget: string;
  views?: number;
  createdAt?: string;
  updatedAt?: string;
}

export interface HealthResponse {
  status: string;
  service: string;
  version: string;
  goVersion: string;
  database: string;
  realtimeClients: number;
  uptimeSec: number;
  cards: number;
  timestamp: string;
}

export interface QRResponse {
  dataUrl: string;
  size: number;
  bytes: number;
}

export interface RealtimeEvent {
  type: 'card.created' | 'card.updated' | 'card.deleted' | 'card.viewed';
  card?: DevCard;
  cardId?: string;
  timestamp: string;
}

export interface ThemeMeta {
  id: CardTheme;
  label: string;
  desc: string;
  swatch: string;
  qrFg: string;
  qrBg: string;
}

export const THEMES: ThemeMeta[] = [
  {
    id: 'midnight',
    label: 'Midnight',
    desc: 'Obsidian terminal',
    swatch: 'linear-gradient(135deg, #0f172a 0%, #1e293b 100%)',
    qrFg: '#0f172a',
    qrBg: '#ffffff',
  },
  {
    id: 'cyber',
    label: 'Cyber Indigo',
    desc: 'Neon violet glow',
    swatch: 'linear-gradient(135deg, #1e1b4b 0%, #4338ca 100%)',
    qrFg: '#312e81',
    qrBg: '#ffffff',
  },
  {
    id: 'emerald',
    label: 'Emerald Ops',
    desc: 'Matrix DevOps',
    swatch: 'linear-gradient(135deg, #022c22 0%, #065f46 100%)',
    qrFg: '#064e3b',
    qrBg: '#ffffff',
  },
  {
    id: 'paper',
    label: 'Clean Paper',
    desc: 'Minimalist light',
    swatch: 'linear-gradient(135deg, #ffffff 0%, #e2e8f0 100%)',
    qrFg: '#0f172a',
    qrBg: '#ffffff',
  },
];

export function createEmptyCard(): DevCard {
  return {
    name: '',
    role: '',
    company: '',
    bio: '',
    location: '',
    email: '',
    github: '',
    website: '',
    linkedin: '',
    avatarUrl: '',
    skills: [],
    theme: 'midnight',
    qrMode: 'url',
    qrTarget: '',
  };
}

export function buildVCardPreview(card: DevCard): string {
  const lines = [
    'BEGIN:VCARD',
    'VERSION:3.0',
    `FN:${card.name.trim() || 'Developer'}`,
  ];
  if (card.company.trim()) lines.push(`ORG:${card.company.trim()}`);
  if (card.role.trim()) lines.push(`TITLE:${card.role.trim()}`);
  if (card.email.trim()) lines.push(`EMAIL;TYPE=INTERNET:${card.email.trim()}`);
  const url =
    card.website.trim() ||
    (card.github.trim() ? `https://github.com/${card.github.replace(/^@/, '').trim()}` : '');
  if (url) lines.push(`URL:${url}`);
  if (card.location.trim()) lines.push(`ADR;TYPE=WORK:;;${card.location.trim()};;;;`);
  lines.push('END:VCARD');
  return lines.join('\r\n');
}

export function resolveQRPayload(card: DevCard, shareUrl?: string): string {
  if (card.qrMode === 'vcard') {
    return buildVCardPreview(card);
  }
  if (card.qrTarget.trim()) {
    return card.qrTarget.trim();
  }
  if (shareUrl) {
    return shareUrl;
  }
  if (card.id) {
    return `${window.location.origin}/c/${card.id}`;
  }
  if (card.website.trim()) {
    return card.website.trim();
  }
  if (card.github.trim()) {
    return `https://github.com/${card.github.replace(/^@/, '').trim()}`;
  }
  return window.location.origin;
}
