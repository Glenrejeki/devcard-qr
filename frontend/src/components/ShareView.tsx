import { useEffect, useRef, useState } from 'react';
import { toPng } from 'html-to-image';
import { ArrowLeft, Contact, Download, Eye, QrCode } from 'lucide-react';
import { downloadVCard, generateQR, recordCardView } from '../api';
import { THEMES, resolveQRPayload, type DevCard } from '../types';
import { CardPreview } from './CardPreview';

interface ShareViewProps {
  cardId: string;
}

export function ShareView({ cardId }: ShareViewProps) {
  const [card, setCard] = useState<DevCard | null>(null);
  const [qrDataUrl, setQrDataUrl] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);
  const cardRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let active = true;
    // Record a real-time view in SQLite and load latest card state
    recordCardView(cardId)
      .then(async (found) => {
        if (!active) return;
        setCard(found);
        const theme = THEMES.find((t) => t.id === found.theme) ?? THEMES[0];
        const payload = resolveQRPayload(found, window.location.href);
        const qr = await generateQR({
          data: payload,
          size: 320,
          fg: theme.qrFg,
          bg: theme.qrBg,
        });
        if (active) setQrDataUrl(qr.dataUrl);
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : 'Card not found');
      });

    return () => {
      active = false;
    };
  }, [cardId]);

  const handleDownloadPng = async () => {
    if (!cardRef.current || !card) return;
    setExporting(true);
    try {
      const dataUrl = await toPng(cardRef.current, { pixelRatio: 2, cacheBust: true });
      const a = document.createElement('a');
      a.href = dataUrl;
      a.download = `${card.name.toLowerCase().replace(/[^a-z0-9]+/g, '-')}-devcard.png`;
      a.click();
    } finally {
      setExporting(false);
    }
  };

  return (
    <div className="share-page">
      <div className="share-topbar">
        <a href="/" className="btn-secondary">
          <ArrowLeft size={15} />
          Back to DevCard Studio
        </a>
        {card && (
          <span className="views-chip">
            <Eye size={13} />
            {card.views ?? 1} views
          </span>
        )}
      </div>

      {error ? (
        <div className="share-error">
          <h2>Card Not Found</h2>
          <p>{error}</p>
          <a href="/" className="btn-primary">
            Create Your Own DevCard
          </a>
        </div>
      ) : !card ? (
        <div className="share-loading">Loading developer card from SQLite...</div>
      ) : (
        <div className="share-content">
          <CardPreview
            ref={cardRef}
            card={card}
            qrDataUrl={qrDataUrl}
            qrLoading={!qrDataUrl}
            qrLabel={
              card.qrMode === 'vcard'
                ? 'Add directly to contacts'
                : 'Verified DevCard QR'
            }
          />

          <div className="share-actions">
            <button
              type="button"
              className="btn-primary"
              onClick={handleDownloadPng}
              disabled={exporting}
            >
              <Download size={16} />
              {exporting ? 'Exporting...' : 'Download Card PNG'}
            </button>
            {qrDataUrl && (
              <a
                href={qrDataUrl}
                download={`devcard-qr-${card.id}.png`}
                className="btn-secondary"
              >
                <QrCode size={16} />
                Download QR PNG
              </a>
            )}
            <button
              type="button"
              className="btn-secondary"
              onClick={() => void downloadVCard(card)}
            >
              <Contact size={16} />
              Save Contact (.vcf)
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
