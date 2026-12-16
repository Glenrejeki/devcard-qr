import { useState, type KeyboardEvent } from 'react';
import { Plus, QrCode, Sparkles, User, X } from 'lucide-react';
import { THEMES, type CardTheme, type DevCard, type QRMode } from '../types';

interface CardEditorProps {
  card: DevCard;
  editingId: string | null;
  onChange: (next: DevCard) => void;
}

const SUGGESTED_SKILLS = [
  'Go',
  'React',
  'TypeScript',
  'Docker',
  'Kubernetes',
  'SQLite',
  'PostgreSQL',
  'Linux',
  'CI/CD',
  'Terraform',
];

export function CardEditor({ card, editingId, onChange }: CardEditorProps) {
  const [skillInput, setSkillInput] = useState('');

  const update = <K extends keyof DevCard>(field: K, value: DevCard[K]) => {
    onChange({ ...card, [field]: value });
  };

  const addSkill = (raw: string) => {
    const clean = raw.trim();
    if (!clean || card.skills.length >= 10) return;
    const exists = card.skills.some((s) => s.toLowerCase() === clean.toLowerCase());
    if (exists) {
      setSkillInput('');
      return;
    }
    update('skills', [...card.skills, clean]);
    setSkillInput('');
  };

  const removeSkill = (target: string) => {
    update(
      'skills',
      card.skills.filter((s) => s !== target),
    );
  };

  const handleSkillKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault();
      addSkill(skillInput);
    }
  };

  return (
    <div className="editor-panel">
      {editingId && (
        <div className="editing-banner">
          <span>
            Editing saved card <strong className="mono">/c/{editingId}</strong>
          </span>
          <small>Changes will update live in SQLite &amp; sync to all open tabs</small>
        </div>
      )}

      {/* Theme Selector */}
      <section className="editor-section">
        <div className="section-title">
          <Sparkles size={15} />
          <h3>Card Theme</h3>
        </div>
        <div className="theme-grid">
          {THEMES.map((t) => (
            <button
              key={t.id}
              type="button"
              className={`theme-option ${card.theme === t.id ? 'active' : ''}`}
              onClick={() => update('theme', t.id as CardTheme)}
            >
              <span className="theme-swatch" style={{ background: t.swatch }} />
              <span className="theme-meta">
                <strong>{t.label}</strong>
                <small>{t.desc}</small>
              </span>
            </button>
          ))}
        </div>
      </section>

      {/* Profile Identity */}
      <section className="editor-section">
        <div className="section-title">
          <User size={15} />
          <h3>Developer Profile</h3>
        </div>

        <div className="form-grid">
          <label className="field">
            <span>Full Name *</span>
            <input
              type="text"
              value={card.name}
              maxLength={80}
              placeholder="Enter full name"
              onChange={(e) => update('name', e.target.value)}
            />
          </label>

          <label className="field">
            <span>Role / Title</span>
            <input
              type="text"
              value={card.role}
              placeholder="e.g. Full-Stack / DevOps Engineer"
              onChange={(e) => update('role', e.target.value)}
            />
          </label>

          <label className="field">
            <span>Company / Org</span>
            <input
              type="text"
              value={card.company}
              placeholder="Company or community"
              onChange={(e) => update('company', e.target.value)}
            />
          </label>

          <label className="field">
            <span>Location</span>
            <input
              type="text"
              value={card.location}
              placeholder="City, Country"
              onChange={(e) => update('location', e.target.value)}
            />
          </label>
        </div>

        <label className="field full">
          <span>Short Bio</span>
          <textarea
            rows={2}
            maxLength={280}
            value={card.bio}
            placeholder="Write a short summary of what you build..."
            onChange={(e) => update('bio', e.target.value)}
          />
        </label>

        <div className="form-grid">
          <label className="field">
            <span>Email</span>
            <input
              type="email"
              value={card.email}
              placeholder="name@domain.com"
              onChange={(e) => update('email', e.target.value)}
            />
          </label>

          <label className="field">
            <span>GitHub Username</span>
            <input
              type="text"
              value={card.github}
              placeholder="username"
              onChange={(e) => update('github', e.target.value)}
            />
          </label>

          <label className="field">
            <span>Website / Portfolio</span>
            <input
              type="url"
              value={card.website}
              placeholder="https://your-portfolio.dev"
              onChange={(e) => update('website', e.target.value)}
            />
          </label>

          <label className="field">
            <span>LinkedIn URL</span>
            <input
              type="url"
              value={card.linkedin}
              placeholder="https://linkedin.com/in/username"
              onChange={(e) => update('linkedin', e.target.value)}
            />
          </label>
        </div>

        <label className="field full">
          <span>Avatar Image URL (optional — leave blank for initials)</span>
          <input
            type="url"
            value={card.avatarUrl}
            placeholder="https://..."
            onChange={(e) => update('avatarUrl', e.target.value)}
          />
        </label>
      </section>

      {/* Skills */}
      <section className="editor-section">
        <div className="section-title">
          <h3>Tech Stack ({card.skills.length}/10)</h3>
        </div>

        <div className="skill-input-row">
          <input
            type="text"
            value={skillInput}
            placeholder="Add a skill and press Enter..."
            onChange={(e) => setSkillInput(e.target.value)}
            onKeyDown={handleSkillKeyDown}
          />
          <button
            type="button"
            className="btn-secondary"
            onClick={() => addSkill(skillInput)}
          >
            <Plus size={15} />
            Add
          </button>
        </div>

        <div className="skill-editor-chips">
          {card.skills.map((skill) => (
            <span key={skill} className="editor-chip">
              {skill}
              <button
                type="button"
                aria-label={`Remove ${skill}`}
                onClick={() => removeSkill(skill)}
              >
                <X size={12} />
              </button>
            </span>
          ))}
        </div>

        <div className="skill-suggestions">
          {SUGGESTED_SKILLS.filter(
            (s) => !card.skills.some((curr) => curr.toLowerCase() === s.toLowerCase()),
          )
            .slice(0, 6)
            .map((s) => (
              <button
                key={s}
                type="button"
                className="suggestion-chip"
                onClick={() => addSkill(s)}
              >
                + {s}
              </button>
            ))}
        </div>
      </section>

      {/* QR Settings */}
      <section className="editor-section">
        <div className="section-title">
          <QrCode size={15} />
          <h3>QR Code Payload (Go Engine)</h3>
        </div>

        <div className="segmented-control">
          <button
            type="button"
            className={card.qrMode === 'url' ? 'active' : ''}
            onClick={() => update('qrMode', 'url' as QRMode)}
          >
            Profile URL / Link
          </button>
          <button
            type="button"
            className={card.qrMode === 'vcard' ? 'active' : ''}
            onClick={() => update('qrMode', 'vcard' as QRMode)}
          >
            vCard 3.0 Contact
          </button>
        </div>

        {card.qrMode === 'url' ? (
          <label className="field full">
            <span>QR Target URL (optional — defaults to share link or website)</span>
            <input
              type="url"
              value={card.qrTarget}
              placeholder="https://..."
              onChange={(e) => update('qrTarget', e.target.value)}
            />
          </label>
        ) : (
          <p className="helper-note">
            Scanning this QR code prompts mobile devices to save{' '}
            <strong>{card.name.trim() || 'this developer'}</strong>&apos;s contact details
            directly into Contacts.
          </p>
        )}
      </section>
    </div>
  );
}
