import { useState, useEffect, useRef } from 'react';
import { api } from '../api';
import {
    Globe2, Plus, Trash2, Cloud, CloudOff, CheckCircle, AlertCircle, Loader, Settings2
} from 'lucide-react';
import ConfirmDialog from '../components/ConfirmDialog';
import { useLanguage } from '../LanguageContext';

const PROVIDERS = [
    { id: 'dnshe', label: 'DNSHE' },
    { id: 'ipv64', label: 'IPv64.net' },
];

const ProviderZones = () => {
    const { t } = useLanguage();
    // Suffixes are cached per provider so switching tabs does not show the
    // previous provider's list while the new request is in flight.
    const zonesCacheRef = useRef({});
    const requestedRef = useRef({});
    const activeProviderRef = useRef('dnshe');

    const [provider, setProvider] = useState('dnshe');
    const [zones, setZones] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [success, setSuccess] = useState('');

    const [form, setForm] = useState({ zone: '', supportsCloudflare: false });
    const [adding, setAdding] = useState(false);
    const [togglingId, setTogglingId] = useState(null);

    const [deleteTarget, setDeleteTarget] = useState(null);
    const [deleting, setDeleting] = useState(false);

    const showSuccess = (msg) => {
        setSuccess(msg);
        setTimeout(() => setSuccess(''), 4000);
    };

    const loadZones = async (targetProvider) => {
        setLoading(true);
        try {
            const data = await api.getProviderZones(targetProvider);
            const list = Array.isArray(data) ? data : [];
            zonesCacheRef.current[targetProvider] = list;
            if (activeProviderRef.current === targetProvider) {
                setZones(list);
                setError('');
            }
        } catch (err) {
            requestedRef.current[targetProvider] = false;
            if (activeProviderRef.current === targetProvider) {
                setError(err.message);
            }
        } finally {
            if (activeProviderRef.current === targetProvider) {
                setLoading(false);
            }
        }
    };

    useEffect(() => {
        activeProviderRef.current = provider;
        const cached = zonesCacheRef.current[provider];
        if (cached) {
            setZones(cached);
            setError('');
            setLoading(false);
            return;
        }
        // React StrictMode runs the effect twice; only fire one request.
        if (requestedRef.current[provider]) return;
        requestedRef.current[provider] = true;
        setZones([]);
        loadZones(provider);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [provider]);

    const handleAdd = async (e) => {
        e.preventDefault();
        setAdding(true);
        setError('');
        try {
            await api.createProviderZone({
                provider_type: provider,
                zone: form.zone.trim().toLowerCase(),
                supports_cloudflare: form.supportsCloudflare,
            });
            showSuccess(t.providerZones.add.success.replace('{zone}', form.zone.trim().toLowerCase()));
            setForm({ zone: '', supportsCloudflare: false });
            await loadZones(provider);
        } catch (err) {
            setError(err.message);
        } finally {
            setAdding(false);
        }
    };

    const handleToggleCloudflare = async (zone) => {
        setTogglingId(zone.id);
        setError('');
        try {
            await api.updateProviderZone(zone.id, { supports_cloudflare: !zone.supports_cloudflare });
            showSuccess(t.providerZones.toggle.success.replace('{zone}', zone.zone));
            const next = zones.map(item => item.id === zone.id
                ? { ...item, supports_cloudflare: !zone.supports_cloudflare }
                : item);
            zonesCacheRef.current[provider] = next;
            setZones(next);
        } catch (err) {
            setError(err.message);
        } finally {
            setTogglingId(null);
        }
    };

    const handleDelete = async () => {
        if (!deleteTarget) return;
        setDeleting(true);
        try {
            await api.deleteProviderZone(deleteTarget.id);
            showSuccess(t.providerZones.delete.success.replace('{zone}', deleteTarget.zone));
            setDeleteTarget(null);
            await loadZones(provider);
        } catch (err) {
            setError(err.message);
        } finally {
            setDeleting(false);
        }
    };

    return (
        <div>
            <div style={{ marginBottom: '1.5rem' }}>
                <h2 style={{ fontSize: '1.5rem', fontWeight: 'bold', letterSpacing: '-0.02em', margin: 0, display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    <Settings2 size={20} />
                    {t.providerZones.title}
                </h2>
                <p style={{ color: 'var(--text-secondary)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
                    {t.providerZones.subtitle}
                </p>
            </div>

            <div style={{ display: 'flex', gap: '0.5rem', marginBottom: '1rem', flexWrap: 'wrap' }}>
                {PROVIDERS.map(item => (
                    <button
                        key={item.id}
                        type="button"
                        onClick={() => setProvider(item.id)}
                        className={provider === item.id ? 'btn btn-primary' : 'btn btn-secondary'}
                        style={{ height: '34px', padding: '0 14px' }}
                    >
                        {item.label}
                    </button>
                ))}
            </div>

            {error && (
                <div style={{ color: 'var(--danger)', marginBottom: '1rem', padding: '0.75rem 1rem', backgroundColor: 'rgba(255, 0, 0, 0.05)', border: '1px solid rgba(255, 0, 0, 0.15)', borderRadius: 'var(--radius-sm)', fontSize: '14px' }}>
                    {t.common.error}: {error}
                </div>
            )}
            {success && (
                <div style={{ color: 'var(--success)', marginBottom: '1rem', padding: '0.75rem 1rem', backgroundColor: 'rgba(0, 224, 84, 0.05)', border: '1px solid rgba(0, 224, 84, 0.15)', borderRadius: 'var(--radius-sm)', fontSize: '14px', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    <CheckCircle size={14} />
                    {success}
                </div>
            )}

            <form onSubmit={handleAdd} className="domain-list-card" style={{ marginBottom: '1rem' }}>
                <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center', flexWrap: 'wrap' }}>
                    <input
                        type="text"
                        className="form-input"
                        placeholder={t.providerZones.add.placeholder}
                        value={form.zone}
                        onChange={e => setForm(prev => ({ ...prev, zone: e.target.value }))}
                        required
                        style={{ flex: '1 1 220px', height: '36px' }}
                    />
                    <label style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', fontSize: '0.85rem', color: 'var(--text-secondary)', cursor: 'pointer' }}>
                        <input
                            type="checkbox"
                            checked={form.supportsCloudflare}
                            onChange={e => setForm(prev => ({ ...prev, supportsCloudflare: e.target.checked }))}
                        />
                        {t.providerZones.add.supportsCloudflare}
                    </label>
                    <button
                        type="submit"
                        className="btn btn-primary"
                        style={{ height: '36px', padding: '0 14px', display: 'flex', alignItems: 'center', gap: '0.4rem' }}
                        disabled={adding}
                    >
                        {adding ? <Loader size={14} className="spin" style={{ animation: 'spin 1s linear infinite' }} /> : <Plus size={15} />}
                        {t.providerZones.add.button}
                    </button>
                </div>
                <p style={{ margin: '0.5rem 0 0', fontSize: '0.78rem', color: 'var(--text-tertiary)' }}>
                    {t.providerZones.add.hint}
                </p>
            </form>

            {loading ? (
                <div style={{ textAlign: 'center', padding: '3rem' }}>
                    <div className="spinner" style={{ margin: '0 auto 1rem' }}></div>
                    <p style={{ color: 'var(--text-secondary)', fontSize: '0.875rem' }}>{t.providerZones.loading}</p>
                </div>
            ) : (
                <div style={{ display: 'grid', gap: '0.75rem' }}>
                    {zones.map(zone => (
                        <div key={zone.id} className="domain-list-card">
                            <div className="domain-card-layout" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '1rem' }}>
                                <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center', minWidth: 0, flex: 1 }}>
                                    <Globe2 size={18} style={{ color: 'var(--text-secondary)', flexShrink: 0 }} />
                                    <div style={{ minWidth: 0 }}>
                                        <h3 className="font-mono" style={{ fontSize: '15px', fontWeight: 600, margin: 0, marginBottom: '0.25rem', color: 'var(--text-primary)', wordBreak: 'break-all' }}>
                                            {zone.zone}
                                        </h3>
                                        <span
                                            className="badge"
                                            style={{
                                                gap: '0.25rem',
                                                background: zone.supports_cloudflare ? 'rgba(0, 112, 243, 0.1)' : 'rgba(128, 128, 128, 0.1)',
                                                color: zone.supports_cloudflare ? 'var(--accent-primary)' : 'var(--text-secondary)',
                                                border: `1px solid ${zone.supports_cloudflare ? 'rgba(0, 112, 243, 0.2)' : 'var(--border-color)'}`,
                                            }}
                                        >
                                            {zone.supports_cloudflare ? <Cloud size={11} /> : <CloudOff size={11} />}
                                            {zone.supports_cloudflare ? t.providerZones.supportsCF : t.providerZones.noCF}
                                        </span>
                                    </div>
                                </div>
                                <div className="domain-card-actions" style={{ display: 'flex', gap: '0.5rem', flexShrink: 0 }}>
                                    <button
                                        type="button"
                                        onClick={() => handleToggleCloudflare(zone)}
                                        className="btn btn-secondary"
                                        title={zone.supports_cloudflare ? t.providerZones.toggle.disable : t.providerZones.toggle.enable}
                                        style={{ fontSize: '13px', padding: '0 10px', height: '32px', display: 'flex', alignItems: 'center', gap: '0.3rem' }}
                                        disabled={togglingId === zone.id}
                                    >
                                        {togglingId === zone.id
                                            ? <Loader size={13} className="spin" style={{ animation: 'spin 1s linear infinite' }} />
                                            : (zone.supports_cloudflare ? <CloudOff size={13} /> : <Cloud size={13} />)}
                                        {zone.supports_cloudflare ? t.providerZones.toggle.disable : t.providerZones.toggle.enable}
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setDeleteTarget(zone)}
                                        className="btn btn-secondary"
                                        title={t.providerZones.delete.button}
                                        style={{ fontSize: '13px', padding: '0 10px', height: '32px', color: 'var(--danger)', display: 'flex', alignItems: 'center', gap: '0.3rem' }}
                                    >
                                        <Trash2 size={13} />
                                    </button>
                                </div>
                            </div>
                        </div>
                    ))}
                    {zones.length === 0 && (
                        <div style={{ textAlign: 'center', padding: '3rem', color: 'var(--text-secondary)', border: '1px dashed var(--border-color)', borderRadius: 'var(--radius-md)' }}>
                            {t.providerZones.empty}
                        </div>
                    )}
                </div>
            )}

            <div style={{ display: 'flex', alignItems: 'flex-start', gap: '0.5rem', marginTop: '1.25rem', padding: '0.75rem 1rem', backgroundColor: 'rgba(255, 140, 0, 0.06)', border: '1px solid rgba(255, 140, 0, 0.18)', borderRadius: 'var(--radius-sm)', fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
                <AlertCircle size={14} style={{ color: '#ff8c42', flexShrink: 0, marginTop: '1px' }} />
                <span>{t.providerZones.notice}</span>
            </div>

            <ConfirmDialog
                isOpen={!!deleteTarget}
                onClose={() => !deleting && setDeleteTarget(null)}
                onConfirm={handleDelete}
                title={t.providerZones.delete.confirmTitle}
                message={deleteTarget ? t.providerZones.delete.confirmMessage.replace('{zone}', deleteTarget.zone) : ''}
                confirmText={t.providerZones.delete.button}
                loading={deleting}
            />
        </div>
    );
};

export default ProviderZones;
