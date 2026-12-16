import { Database, ExternalLink, Eye, Pencil, Radio, Search, Trash2 } from 'lucide-react';
import { THEMES, type DevCard } from '../types';

interface LiveDirectoryProps {
  cards: DevCard[];
  loading: boolean;
  realtimeConnected: boolean;
  searchQuery: string;
  themeFilter: string;
  activeEditId: string | null;
  onSearchChange: (q: string) => void;
  onThemeFilterChange: (theme: string) => void;
  onEdit: (card: DevCard) => void;
  onDelete: (id: string) => void;
}

export function LiveDirectory({
  cards,
  loading,
  realtimeConnected,
  searchQuery,
  themeFilter,
  activeEditId,
  onSearchChange,
  onThemeFilterChange,
  onEdit,
  onDelete,
}: LiveDirectoryProps) {
  return (
    <section className="directory-section">
      <div className="directory-header">
        <div className="directory-title-group">
          <div className="directory-title-row">
            <Database size={16} />
            <h2>Live Database Directory</h2>
            <span className="count-badge">{cards.length}</span>
          </div>
          <p>
            Stored dynamically in SQLite and synced in real time across browsers via SSE.
          </p>
        </div>

        <div className={`realtime-badge ${realtimeConnected ? 'live' : 'reconnecting'}`}>
          <Radio size={13} />
          <span>{realtimeConnected ? 'Realtime Sync Active' : 'Reconnecting...'}</span>
        </div>
      </div>

      {/* Dynamic SQL Search & Filter Bar */}
      <div className="directory-controls">
        <div className="search-input-wrap">
          <Search size={15} />
          <input
            type="search"
            value={searchQuery}
            placeholder="Search by name, role, company, skill, or location..."
            onChange={(e) => onSearchChange(e.target.value)}
          />
        </div>

        <div className="filter-pills">
          <button
            type="button"
            className={`filter-pill ${themeFilter === 'all' ? 'active' : ''}`}
            onClick={() => onThemeFilterChange('all')}
          >
            All
          </button>
          {THEMES.map((t) => (
            <button
              key={t.id}
              type="button"
              className={`filter-pill ${themeFilter === t.id ? 'active' : ''}`}
              onClick={() => onThemeFilterChange(t.id)}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      {/* Cards Grid */}
      {loading ? (
        <div className="empty-state">Querying SQLite database...</div>
      ) : cards.length === 0 ? (
        <div className="empty-state">
          {searchQuery || themeFilter !== 'all'
            ? 'No cards match your current search or filter.'
            : 'Database is currently empty. Fill out the form above and click "Save to Database" to create your first live DevCard.'}
        </div>
      ) : (
        <div className="directory-grid">
          {cards.map((c) => {
            const isEditing = activeEditId === c.id;
            return (
              <article
                key={c.id}
                className={`directory-card ${isEditing ? 'editing' : ''}`}
              >
                <div className="directory-card-top">
                  <div className="directory-card-identity">
                    <strong>{c.name}</strong>
                    <span className="theme-pill">{c.theme}</span>
                  </div>
                  <span className="views-chip" title="Live share page views">
                    <Eye size={12} />
                    {c.views ?? 0}
                  </span>
                </div>

                <p className="directory-card-role">
                  {c.role || 'Developer'}
                  {c.company ? ` @ ${c.company}` : ''}
                </p>

                {c.skills.length > 0 && (
                  <div className="directory-skills">
                    {c.skills.slice(0, 4).map((s) => (
                      <span key={s} className="mini-skill">
                        {s}
                      </span>
                    ))}
                    {c.skills.length > 4 && (
                      <span className="mini-skill">+{c.skills.length - 4}</span>
                    )}
                  </div>
                )}

                <div className="directory-card-footer">
                  <span className="mono card-id-label">/c/{c.id}</span>
                  <div className="directory-card-actions">
                    <button
                      type="button"
                      className="btn-secondary btn-sm"
                      onClick={() => onEdit(c)}
                    >
                      <Pencil size={13} />
                      Edit
                    </button>
                    {c.id && (
                      <a
                        href={`/c/${c.id}`}
                        className="btn-secondary btn-sm"
                        title="Open shareable card"
                      >
                        <ExternalLink size={13} />
                      </a>
                    )}
                    {c.id && (
                      <button
                        type="button"
                        className="btn-danger btn-sm"
                        onClick={() => onDelete(c.id!)}
                        aria-label={`Delete ${c.name}`}
                      >
                        <Trash2 size={13} />
                      </button>
                    )}
                  </div>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
