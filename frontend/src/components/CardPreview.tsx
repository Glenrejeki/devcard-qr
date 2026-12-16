import { forwardRef } from 'react';
import {
  Building2,
  Github,
  Globe,
  Linkedin,
  Mail,
  MapPin,
  QrCode,
  Terminal,
} from 'lucide-react';
import type { DevCard } from '../types';

interface CardPreviewProps {
  card: DevCard;
  qrDataUrl: string | null;
  qrLoading: boolean;
  qrLabel: string;
}

function getInitials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return 'DV';
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

function cleanDisplayUrl(url: string): string {
  return url.replace(/^https?:\/\//i, '').replace(/\/$/, '');
}

export const CardPreview = forwardRef<HTMLDivElement, CardPreviewProps>(
  ({ card, qrDataUrl, qrLoading, qrLabel }, ref) => {
    const avatarSrc = card.avatarUrl.trim();

    return (
      <div ref={ref} className={`devcard theme-${card.theme}`}>
        <div className="devcard-glow" aria-hidden="true" />

        {/* Top terminal-inspired bar */}
        <div className="devcard-topbar">
          <div className="devcard-dots" aria-hidden="true">
            <span />
            <span />
            <span />
          </div>
          <div className="devcard-badge">
            <Terminal size={12} />
            <span>devcard.qr</span>
          </div>
        </div>

        {/* Main body */}
        <div className="devcard-body">
          <div className="devcard-info">
            <div className="devcard-header">
              <div className="devcard-avatar">
                {avatarSrc ? (
                  <img src={avatarSrc} alt={card.name} crossOrigin="anonymous" />
                ) : (
                  <span>{getInitials(card.name)}</span>
                )}
              </div>
              <div className="devcard-identity">
                <h2>{card.name || 'Your Name'}</h2>
                <p className="devcard-role">{card.role || 'Software Engineer'}</p>
                {card.company && (
                  <p className="devcard-company">
                    <Building2 size={13} />
                    <span>{card.company}</span>
                  </p>
                )}
              </div>
            </div>

            {card.bio && <p className="devcard-bio">{card.bio}</p>}

            {/* Tech Stack */}
            {card.skills.length > 0 && (
              <div className="devcard-skills">
                {card.skills.map((skill) => (
                  <span key={skill} className="skill-pill">
                    {skill}
                  </span>
                ))}
              </div>
            )}

            {/* Contact Links */}
            <div className="devcard-links">
              {card.location && (
                <div className="link-item">
                  <MapPin size={13} />
                  <span>{card.location}</span>
                </div>
              )}
              {card.email && (
                <div className="link-item">
                  <Mail size={13} />
                  <span>{card.email}</span>
                </div>
              )}
              {card.github && (
                <div className="link-item">
                  <Github size={13} />
                  <span>github.com/{card.github.replace(/^@/, '')}</span>
                </div>
              )}
              {card.website && (
                <div className="link-item">
                  <Globe size={13} />
                  <span>{cleanDisplayUrl(card.website)}</span>
                </div>
              )}
              {card.linkedin && (
                <div className="link-item">
                  <Linkedin size={13} />
                  <span>{cleanDisplayUrl(card.linkedin)}</span>
                </div>
              )}
            </div>
          </div>

          {/* QR Code Panel */}
          <div className="devcard-qr-panel">
            <div className="qr-frame">
              {qrDataUrl ? (
                <img
                  src={qrDataUrl}
                  alt="Developer QR Code"
                  className={qrLoading ? 'qr-img loading' : 'qr-img'}
                />
              ) : (
                <div className="qr-placeholder">
                  <QrCode size={42} />
                  <span>Generating...</span>
                </div>
              )}
            </div>
            <div className="qr-caption">
              <span className="qr-mode-tag">
                {card.qrMode === 'vcard' ? 'vCard Contact' : 'Scan to Connect'}
              </span>
              <span className="qr-subtext">{qrLabel}</span>
            </div>
          </div>
        </div>
      </div>
    );
  },
);

CardPreview.displayName = 'CardPreview';
