import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { toPng } from 'html-to-image';
import {
  Activity,
  Check,
  Contact,
  Copy,
  Download,
  PlusCircle,
  QrCode,
  Save,
  Share2,
} from 'lucide-react';
import {
  createCard,
  deleteCard,
  downloadVCard,
  fetchCards,
  fetchHealth,
  generateQR,
  updateCard,
} from './api';
import { CardEditor } from './components/CardEditor';
import { CardPreview } from './components/CardPreview';
import { LiveDirectory } from './components/LiveDirectory';
import { ShareView } from './components/ShareView';
import {
  THEMES,
  createEmptyCard,
  resolveQRPayload,
  type DevCard,
  type HealthResponse,
  type RealtimeEvent,
} from './types';

function extractShareId(pathname: string): string | null {
  const match = pathname.match(/^\/c\/([a-zA-Z0-9_-]+)\/?$/);
  return match ? match[1] : null;
}

export function App() {
  const shareId = extractShareId(window.location.pathname);
  if (shareId) {
    return <ShareView cardId={shareId} />;
  }

  return <StudioApp />;
}

function StudioApp() {
  const [card, setCard] = useState<DevCard>(createEmptyCard);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [qrDataUrl, setQrDataUrl] = useState<string | null>(null);
  const [qrLoading, setQrLoading] = useState(false);
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [realtimeConnected, setRealtimeConnected] = useState(false);

  const [cards, setCards] = useState<DevCard[]>([]);
  const [cardsLoading, setCardsLoading] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [themeFilter, setThemeFilter] = useState('all');

  const [saving, setSaving] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [lastSavedId, setLastSavedId] = useState<string | null>(null);
  const [toast, setToast] = useState<string | null>(null);

  const cardRef = useRef<HTMLDivElement>(null);

  const showToast = useCallback((msg: string) => {
    setToast(msg);
    window.setTimeout(() => {
      setToast((prev) => (prev === msg ? null : prev));
    }, 3200);
  }, []);

  const currentTheme = useMemo(
    () => THEMES.find((t) => t.id === card.theme) ?? THEMES[0],
    [card.theme],
  );

  const qrPayload = useMemo(() => resolveQRPayload(card), [card]);

  const refreshHealth = useCallback(() => {
    fetchHealth()
      .then((res) => setHealth(res))
      .catch(() => setHealth(null));
  }, []);

  const loadCards = useCallback(
    async (q = searchQuery, theme = themeFilter) => {
      try {
        const list = await fetchCards({ q, theme });
        setCards(list);
      } catch (err) {
        showToast(err instanceof Error ? err.message : 'Failed to load database cards');
      } finally {
        setCardsLoading(false);
      }
    },
    [searchQuery, themeFilter, showToast],
  );

  // Initial health poll
  useEffect(() => {
    refreshHealth();
    const timer = window.setInterval(refreshHealth, 15000);
    return () => window.clearInterval(timer);
  }, [refreshHealth]);

  // Dynamic SQL query when search or theme filter changes
  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadCards(searchQuery, themeFilter);
    }, 180);
    return () => window.clearTimeout(timer);
  }, [searchQuery, themeFilter, loadCards]);

  // Real-time SSE subscription to SQLite database changes
  useEffect(() => {
    const es = new EventSource('/api/events');

    const handleConnected = () => {
      setRealtimeConnected(true);
      refreshHealth();
    };

    const handleRealtimeEvent = (raw: MessageEvent) => {
      try {
        const evt = JSON.parse(raw.data as string) as RealtimeEvent;
        if (evt.type === 'card.deleted' && evt.cardId) {
          setCards((prev) => prev.filter((c) => c.id !== evt.cardId));
          setEditingId((prev) => (prev === evt.cardId ? null : prev));
          setLastSavedId((prev) => (prev === evt.cardId ? null : prev));
        } else {
          // Re-query with active SQL search/filter so view stays consistent
          void loadCards(searchQuery, themeFilter);
        }
        refreshHealth();
      } catch {
        // ignore malformed SSE message
      }
    };

    es.addEventListener('connected', handleConnected);
    es.addEventListener('card.created', handleRealtimeEvent);
    es.addEventListener('card.updated', handleRealtimeEvent);
    es.addEventListener('card.deleted', handleRealtimeEvent);
    es.addEventListener('card.viewed', handleRealtimeEvent);

    es.onerror = () => {
      setRealtimeConnected(false);
    };

    return () => {
      es.close();
    };
  }, [loadCards, refreshHealth, searchQuery, themeFilter]);

  // Debounced live QR code generation via Go backend
  useEffect(() => {
    let cancelled = false;
    setQrLoading(true);
    const timeout = window.setTimeout(() => {
      generateQR({
        data: qrPayload,
        size: 320,
        fg: currentTheme.qrFg,
        bg: currentTheme.qrBg,
      })
        .then((res) => {
          if (!cancelled) setQrDataUrl(res.dataUrl);
        })
        .catch(() => {
          if (!cancelled) setQrDataUrl(null);
        })
        .finally(() => {
          if (!cancelled) setQrLoading(false);
        });
    }, 220);

    return () => {
      cancelled = true;
      window.clearTimeout(timeout);
    };
  }, [qrPayload, currentTheme]);

  const handleSaveCard = async () => {
    if (!card.name.trim()) {
      showToast('Full Name is required before saving to database.');
      return;
    }
    setSaving(true);
    try {
      const saved = editingId
        ? await updateCard(editingId, card)
        : await createCard(card);
      setCard(saved);
      setEditingId(saved.id ?? null);
      setLastSavedId(saved.id ?? null);
      showToast(
        editingId
          ? `Card "${saved.name}" updated live in SQLite!`
          : `Card "${saved.name}" saved! Link ready: /c/${saved.id}`,
      );
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Failed to save card');
    } finally {
      setSaving(false);
    }
  };

  const handleNewCard = () => {
    setCard(createEmptyCard());
    setEditingId(null);
    setLastSavedId(null);
    showToast('Started a fresh blank DevCard.');
  };

  const handleEditFromDirectory = (selected: DevCard) => {
    setCard(selected);
    setEditingId(selected.id ?? null);
    setLastSavedId(selected.id ?? null);
    window.scrollTo({ top: 0, behavior: 'smooth' });
    showToast(`Editing "${selected.name}" from database.`);
  };

  const handleDeleteCard = async (id: string) => {
    try {
      await deleteCard(id);
      if (editingId === id) {
        setCard(createEmptyCard());
        setEditingId(null);
      }
      if (lastSavedId === id) setLastSavedId(null);
      showToast('Card deleted from SQLite database.');
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Delete failed');
    }
  };

  const handleCopyShareLink = async () => {
    if (!lastSavedId) return;
    const url = `${window.location.origin}/c/${lastSavedId}`;
    try {
      await navigator.clipboard.writeText(url);
      showToast('Shareable link copied to clipboard!');
    } catch {
      showToast(url);
    }
  };

  const handleExportPng = async () => {
    if (!cardRef.current) return;
    setExporting(true);
    try {
      const dataUrl = await toPng(cardRef.current, {
        pixelRatio: 2,
        cacheBust: true,
      });
      const a = document.createElement('a');
      const slug = (card.name || 'devcard').toLowerCase().replace(/[^a-z0-9]+/g, '-');
      a.href = dataUrl;
      a.download = `${slug}-devcard.png`;
      a.click();
      showToast('Developer card PNG downloaded!');
    } catch {
      showToast('Could not export card PNG (check external avatar CORS).');
    } finally {
      setExporting(false);
    }
  };

  const handleDownloadVCard = async () => {
    if (!card.name.trim()) {
      showToast('Enter a Full Name first to export vCard.');
      return;
    }
    try {
      await downloadVCard(card);
      showToast('Contact vCard (.vcf) downloaded!');
    } catch (err) {
      showToast(err instanceof Error ? err.message : 'Failed to download vCard');
    }
  };

  const qrCaptionLabel = useMemo(() => {
    if (card.qrMode === 'vcard') return 'Saves contact directly';
    return qrPayload.replace(/^https?:\/\//i, '').slice(0, 32);
  }, [card.qrMode, qrPayload]);

  return (
    <div className="app-shell">
      {/* Top Navbar */}
      <header className="navbar">
        <div className="brand">
          <div className="brand-icon">
            <QrCode size={20} />
          </div>
          <div>
            <h1>DevCard QR</h1>
            <p>React + Go + SQLite Realtime Studio</p>
          </div>
        </div>

        <div className="nav-right">
          <div
            className={`status-pill ${health && realtimeConnected ? 'online' : 'offline'}`}
            title={
              health
                ? `DB: ${health.database} • Go ${health.goVersion} • Clients: ${health.realtimeClients} • Uptime ${health.uptimeSec}s`
                : 'Go backend unreachable'
            }
          >
            <Activity size={13} />
            <span>
              {health
                ? `${health.database.toUpperCase()} Live • ${health.cards} cards`
                : 'API Offline'}
            </span>
          </div>

          <button type="button" className="btn-secondary" onClick={handleNewCard}>
            <PlusCircle size={15} />
            New Card
          </button>
        </div>
      </header>

      {/* Main Studio Workspace */}
      <main className="studio-container">
        <div className="studio-layout">
          {/* Left: Editor Controls */}
          <section className="studio-left">
            <CardEditor card={card} editingId={editingId} onChange={setCard} />
          </section>

          {/* Right: Sticky Live Preview + Export Actions */}
          <section className="studio-right">
            <div className="preview-sticky">
              <div className="preview-header">
                <span className="live-indicator">
                  <span className="pulse-dot" />
                  Live Preview
                </span>
                <span className="mono payload-chip">
                  {card.qrMode === 'vcard' ? 'vCard 3.0' : 'URL QR'} • Go PNG Engine
                </span>
              </div>

              <CardPreview
                ref={cardRef}
                card={card}
                qrDataUrl={qrDataUrl}
                qrLoading={qrLoading}
                qrLabel={qrCaptionLabel}
              />

              {/* Action Toolbar */}
              <div className="action-bar">
                <button
                  type="button"
                  className="btn-accent"
                  onClick={handleSaveCard}
                  disabled={saving}
                >
                  <Save size={16} />
                  {saving
                    ? 'Saving...'
                    : editingId
                      ? 'Update in Database'
                      : 'Save to Database'}
                </button>

                <button
                  type="button"
                  className="btn-primary"
                  onClick={handleExportPng}
                  disabled={exporting}
                >
                  <Download size={16} />
                  {exporting ? 'Exporting...' : 'Download PNG'}
                </button>

                {qrDataUrl && (
                  <a
                    href={qrDataUrl}
                    download="devcard-qr.png"
                    className="btn-secondary"
                  >
                    <QrCode size={16} />
                    QR PNG
                  </a>
                )}

                <button
                  type="button"
                  className="btn-secondary"
                  onClick={handleDownloadVCard}
                >
                  <Contact size={16} />
                  .vcf
                </button>
              </div>

              {/* Shareable Link Banner */}
              {lastSavedId && (
                <div className="share-banner">
                  <div className="share-banner-left">
                    <Share2 size={15} />
                    <div>
                      <strong>Shareable Link Active</strong>
                      <p className="mono">
                        {window.location.origin}/c/{lastSavedId}
                      </p>
                    </div>
                  </div>
                  <div className="share-banner-actions">
                    <button
                      type="button"
                      className="btn-secondary btn-sm"
                      onClick={handleCopyShareLink}
                    >
                      <Copy size={13} />
                      Copy
                    </button>
                    <a href={`/c/${lastSavedId}`} className="btn-primary btn-sm">
                      Open
                    </a>
                  </div>
                </div>
              )}
            </div>
          </section>
        </div>

        {/* Real-time Live SQLite Directory */}
        <LiveDirectory
          cards={cards}
          loading={cardsLoading}
          realtimeConnected={realtimeConnected}
          searchQuery={searchQuery}
          themeFilter={themeFilter}
          activeEditId={editingId}
          onSearchChange={setSearchQuery}
          onThemeFilterChange={setThemeFilter}
          onEdit={handleEditFromDirectory}
          onDelete={(id) => void handleDeleteCard(id)}
        />
      </main>

      {toast && (
        <div className="toast" role="status">
          <Check size={15} />
          <span>{toast}</span>
        </div>
      )}
    </div>
  );
}

export default App;
