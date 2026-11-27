import { useState, useEffect, useCallback, useRef } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api';
import {
    Globe2, Search, RefreshCw, Plus, Trash2, ExternalLink,
    Server, AlertCircle, CheckCircle, ToggleLeft, ToggleRight, Loader, Cloud, Activity, Settings2
} from 'lucide-react';
import Modal from '../components/Modal';
import ConfirmDialog from '../components/ConfirmDialog';
import { useLanguage } from '../LanguageContext';
import { findZoneForDomain } from '../utils/providerZones';

const IPv64 = () => {
    const { t, language } = useLanguage();
    const fetchedRef = useRef(false);

    const [accounts, setAccounts] = useState([]);
    const [selectedAccountId, setSelectedAccountId] = useState('');
    const [domains, setDomains] = useState([]);
    const [filteredDomains, setFilteredDomains] = useState([]);
    const [searchTerm, setSearchTerm] = useState('');
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [success, setSuccess] = useState('');

    const [info, setInfo] = useState(null);
    const [infoLoading, setInfoLoading] = useState(false);

    const [registerOpen, setRegisterOpen] = useState(false);
    const [registerForm, setRegisterForm] = useState({ name: '', zone: '' });
    const [registerSubmitting, setRegisterSubmitting] = useState(false);
    const [registerError, setRegisterError] = useState('');
    const [zones, setZones] = useState([]);
    const [zonesLoading, setZonesLoading] = useState(false);

    const [deleteTarget, setDeleteTarget] = useState(null);
    const [deleting, setDeleting] = useState(false);

    const [togglingResolutionId, setTogglingResolutionId] = useState(null);

    const [cfModalOpen, setCfModalOpen] = useState(false);
    const [cfTargetDomain, setCfTargetDomain] = useState(null);
    const [cfAccounts, setCfAccounts] = useState([]);
    const [cfSelectedAccountId, setCfSelectedAccountId] = useState('');
    const [cfSubmitting, setCfSubmitting] = useState(false);
    const [cfError, setCfError] = useState('');

    const selectedAccount = accounts.find(a => String(a.id) === String(selectedAccountId));

    const showSuccess = (msg) => {
        setSuccess(msg);
        setTimeout(() => setSuccess(''), 4000);
    };

    const loadAccounts = useCallback(async () => {
        setLoading(true);
        try {
            const data = await api.ipv64GetAccounts();
            const list = data.accounts || [];
            setAccounts(list);
            if (list.length > 0 && !selectedAccountId) {
                setSelectedAccountId(String(list[0].id));
            }
            setError('');
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }, [selectedAccountId]);

    const loadZones = useCallback(async () => {
        setZonesLoading(true);
        try {
            const data = await api.getProviderZones('ipv64');
            const list = Array.isArray(data) ? data : [];
            setZones(list);
            setRegisterForm(prev => {
                if (prev.zone || list.length === 0) return prev;
                return { ...prev, zone: list[0].zone };
            });
        } catch (err) {
            setError(err.message);
        } finally {
            setZonesLoading(false);
        }
    }, []);

    useEffect(() => {
        if (fetchedRef.current) return;
        fetchedRef.current = true;
        loadAccounts();
        loadZones();
    }, [loadAccounts, loadZones]);

    const loadInfo = useCallback(async () => {
        if (!selectedAccountId) {
            setInfo(null);
            return;
        }
        setInfoLoading(true);
        try {
            const data = await api.ipv64GetAccountInfo(selectedAccountId);
            setInfo(data);
            setError('');
        } catch {
            setInfo(null);
        } finally {
            setInfoLoading(false);
        }
    }, [selectedAccountId]);

    const loadDomains = useCallback(async () => {
        if (!selectedAccountId) {
            setDomains([]);
            setFilteredDomains([]);
            return;
        }
        setLoading(true);
        try {
            const data = await api.ipv64ListDomains(selectedAccountId);
            const list = data.domains || [];
            setDomains(list);
            setFilteredDomains(list);
            setError('');
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }, [selectedAccountId]);

    useEffect(() => {
        loadDomains();
        loadInfo();
    }, [loadDomains, loadInfo]);

    useEffect(() => {
        if (!searchTerm) {
            setFilteredDomains(domains);
        } else {
            const term = searchTerm.toLowerCase();
            setFilteredDomains(domains.filter(d => (d.name || '').toLowerCase().includes(term)));
        }
    }, [searchTerm, domains]);

    const handleRegister = async (e) => {
        e.preventDefault();
        if (!selectedAccountId) return;
        setRegisterSubmitting(true);
        setRegisterError('');
        try {
            const resp = await api.ipv64CreateDomain(selectedAccountId, {
                name: registerForm.name.trim().toLowerCase(),
                zone: registerForm.zone,
            });
            showSuccess(t.ipv64.register.success.replace('{domain}', resp.name || ''));
            setRegisterOpen(false);
            setRegisterForm({ name: '', zone: registerForm.zone });
            await loadDomains();
            loadInfo();
        } catch (err) {
            setRegisterError(err.message);
        } finally {
            setRegisterSubmitting(false);
        }
    };

    const handleDelete = async () => {
        if (!deleteTarget || !selectedAccountId) return;
        setDeleting(true);
        try {
            await api.ipv64DeleteDomain(selectedAccountId, deleteTarget.name);
            showSuccess(t.ipv64.delete.success);
            setDeleteTarget(null);
            await loadDomains();
            loadInfo();
        } catch (err) {
            setError(err.message);
        } finally {
            setDeleting(false);
        }
    };

    const handleToggleResolution = async (domain) => {
        if (!selectedAccountId) return;
        const current = domain.uses_provider_dns !== false;
        const target = !current;
        setTogglingResolutionId(domain.name);
        try {
            await api.ipv64SetResolution(selectedAccountId, domain.name, { uses_provider_dns: target });
            showSuccess(t.ipv64.resolution.updated);
            setDomains(prev => prev.map(d => d.name === domain.name ? { ...d, uses_provider_dns: target } : d));
            setFilteredDomains(prev => prev.map(d => d.name === domain.name ? { ...d, uses_provider_dns: target } : d));
        } catch (err) {
            setError(err.message);
        } finally {
            setTogglingResolutionId(null);
        }
    };

    const openCfModal = async (domain) => {
        setCfTargetDomain(domain);
        setCfError('');
        setCfSelectedAccountId('');
        try {
            const data = await api.getAccountOptions();
            const cfList = (Array.isArray(data) ? data : (data.accounts || [])).filter(a => a.provider_type === 'cloudflare');
            setCfAccounts(cfList);
            if (cfList.length > 0) {
                setCfSelectedAccountId(String(cfList[0].id));
            }
        } catch (err) {
            setCfError(err.message);
        }
        setCfModalOpen(true);
    };

    const handleResolveToCloudflare = async (e) => {
        e.preventDefault();
        if (!cfTargetDomain || !cfSelectedAccountId || !selectedAccountId) return;
        setCfSubmitting(true);
        setCfError('');
        try {
            const resp = await api.ipv64ResolveToCloudflare(selectedAccountId, cfTargetDomain.name, {
                cloudflare_account_id: Number(cfSelectedAccountId),
            });
            const nsList = (resp.name_servers || []).join(', ');
            showSuccess(t.ipv64.resolveToCF.success
                .replace('{domain}', resp.domain_name || cfTargetDomain.name)
                .replace('{zone}', resp.zone_name || '')
                .replace('{ns}', nsList));
            setCfModalOpen(false);
            await loadDomains();
        } catch (err) {
            setCfError(err.message);
        } finally {
            setCfSubmitting(false);
        }
    };

    const fmtDateTime = (ts) => {
        if (!ts) return '—';
        try {
            return new Date(ts).toLocaleString(language === 'en' ? 'en-US' : 'zh-CN', {
                year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
            });
        } catch {
            return ts;
        }
    };

    const domainsPct = info && info.domains_limit ? Math.min(100, Math.round((info.domains_used / info.domains_limit) * 100)) : 0;

    return (
        <div>
            <div style={{ marginBottom: '1.5rem' }}>
                <div className="page-title-row" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '1rem' }}>
                    <div style={{ minWidth: 0, flex: 1 }}>
                        <h2 style={{ fontSize: '1.5rem', fontWeight: 'bold', letterSpacing: '-0.02em', margin: 0 }}>
                            {t.ipv64.title}
                        </h2>
                        <p style={{ color: 'var(--text-secondary)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
                            {t.ipv64.subtitle}
                        </p>
                    </div>
                    <div className="page-actions-bar" style={{ display: 'flex', gap: '0.75rem', alignItems: 'center' }}>
                        <select
                            className="form-input"
                            style={{ height: '34px', minWidth: '180px' }}
                            value={selectedAccountId}
                            aria-label={t.ipv64.selectAccount}
                            onChange={e => setSelectedAccountId(e.target.value)}
                        >
                            {accounts.length === 0 && <option value="">{t.ipv64.noAccounts}</option>}
                            {accounts.map(a => (
                                <option key={a.id} value={a.id}>{a.name}</option>
                            ))}
                        </select>
                        <button
                            onClick={() => { loadDomains(); loadInfo(); }}
                            className="btn btn-secondary"
                            style={{ height: '34px', padding: '0 10px' }}
                            title={t.ipv64.refresh}
                            disabled={!selectedAccountId}
                        >
                            <RefreshCw size={15} className={loading ? 'spin' : ''} style={{ animation: loading ? 'spin 1s linear infinite' : 'none' }} />
                        </button>
                    </div>
                </div>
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

            {accounts.length === 0 && !loading ? (
                <div style={{ textAlign: 'center', padding: '4rem', color: 'var(--text-secondary)', border: '1px dashed var(--border-color)', borderRadius: 'var(--radius-md)' }}>
                    {t.ipv64.noAccounts}
                </div>
            ) : (
                <>
                    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '1rem', marginBottom: '1.5rem' }}>
                        <div style={{ padding: '1rem 1.25rem', border: '1px solid var(--border-color)', borderRadius: 'var(--radius-md)', background: 'var(--bg-secondary)' }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.75rem', fontWeight: 600, fontSize: '0.9rem' }}>
                                <Server size={15} />
                                {t.ipv64.info.title}
                            </div>
                            {infoLoading ? (
                                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', color: 'var(--text-tertiary)', fontSize: '0.8rem' }}>
                                    <Loader size={13} className="spin" style={{ animation: 'spin 1s linear infinite' }} />
                                    {t.ipv64.info.loading}
                                </div>
                            ) : info ? (
                                <div>
                                    <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '0.8rem', marginBottom: '0.4rem', color: 'var(--text-secondary)' }}>
                                        <span>{t.ipv64.info.plan}: <strong style={{ color: 'var(--text-primary)' }}>{info.plan || '—'}</strong></span>
                                        <span>{t.ipv64.info.domainsUsed.replace('{used}', info.domains_used).replace('{limit}', info.domains_limit == null ? t.ipv64.info.unlimited : info.domains_limit)}</span>
                                    </div>
                                    <div style={{ height: '6px', background: 'var(--bg-primary)', borderRadius: '3px', overflow: 'hidden' }}>
                                        <div style={{ width: `${domainsPct}%`, height: '100%', background: info.domains_limit != null && info.domains_used >= info.domains_limit ? 'var(--danger)' : 'var(--accent-primary)', transition: 'width 0.3s' }} />
                                    </div>
                                    <div style={{ display: 'flex', gap: '1rem', marginTop: '0.6rem', fontSize: '0.75rem', color: 'var(--text-tertiary)', flexWrap: 'wrap' }}>
                                        <span>{t.ipv64.info.updates24h.replace('{used}', info.updates_24h_used).replace('{limit}', info.updates_24h_limit == null ? t.ipv64.info.unlimited : info.updates_24h_limit)}</span>
                                        {info.own_domains_used != null && (
                                            <span>{t.ipv64.info.ownDomains.replace('{used}', info.own_domains_used).replace('{limit}', info.own_domains_limit == null ? t.ipv64.info.unlimited : info.own_domains_limit)}</span>
                                        )}
                                        {info.plan_valid_until && <span>{t.ipv64.info.validUntil}: {fmtDateTime(info.plan_valid_until)}</span>}
                                    </div>
                                </div>
                            ) : (
                                <div style={{ fontSize: '0.8rem', color: 'var(--text-tertiary)' }}>—</div>
                            )}
                        </div>
                    </div>

                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '1rem', marginBottom: '1rem', flexWrap: 'wrap' }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', flexWrap: 'wrap' }}>
                            <button
                                onClick={() => {
                                    setRegisterOpen(true);
                                    // Always fall back to a suffix that still exists in the
                                    // configured list, so a newly deleted suffix is not kept.
                                    setRegisterForm(prev => (
                                        zones.some(z => z.zone === prev.zone)
                                            ? prev
                                            : { ...prev, zone: zones[0]?.zone || '' }
                                    ));
                                }}
                                className="btn btn-primary"
                                style={{ height: '34px', padding: '0 12px', display: 'flex', alignItems: 'center', gap: '0.4rem' }}
                                disabled={!selectedAccountId}
                            >
                                <Plus size={15} />
                                {t.ipv64.register.button}
                            </button>
                            <Link
                                to="/provider-zones"
                                className="btn btn-secondary"
                                style={{ height: '34px', padding: '0 12px', display: 'flex', alignItems: 'center', gap: '0.4rem' }}
                                title={t.providerZones.title}
                            >
                                <Settings2 size={15} />
                                {t.providerZones.title}
                            </Link>
                        </div>
                        <div className="search-box-fixed" style={{ position: 'relative' }}>
                            <Search size={14} style={{ position: 'absolute', left: '0.75rem', top: '50%', transform: 'translateY(-50%)', color: 'var(--text-tertiary)' }} />
                            <input
                                type="text"
                                className="form-input"
                                placeholder={t.ipv64.domains.searchPlaceholder}
                                style={{ paddingLeft: '2.25rem', width: '220px', height: '34px' }}
                                value={searchTerm}
                                onChange={e => setSearchTerm(e.target.value)}
                            />
                        </div>
                    </div>

                    {loading && !domains.length ? (
                        <div style={{ textAlign: 'center', padding: '4rem' }}>
                            <div className="spinner" style={{ margin: '0 auto 1rem' }}></div>
                            <p style={{ color: 'var(--text-secondary)', fontSize: '0.875rem' }}>{t.ipv64.domains.loading}</p>
                        </div>
                    ) : (
                        <div style={{ display: 'grid', gap: '0.75rem' }}>
                            {domains.some(d => d.uses_provider_dns === false) && (
                                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', padding: '0.6rem 1rem', backgroundColor: 'rgba(255, 140, 0, 0.06)', border: '1px solid rgba(255, 140, 0, 0.18)', borderRadius: 'var(--radius-sm)', fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
                                    <AlertCircle size={14} style={{ color: '#ff8c42', flexShrink: 0 }} />
                                    <span>{t.ipv64.resolution.thirdPartyHint}</span>
                                </div>
                            )}
                            {filteredDomains.map(domain => {
                                const usesProvider = domain.uses_provider_dns !== false;
                                const zoneCfg = findZoneForDomain(domain.name, zones);
                                const cfSupported = !!(zoneCfg && zoneCfg.supports_cloudflare);
                                return (
                                    <div key={domain.name} className="domain-list-card">
                                        <div className="domain-card-layout" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '1rem' }}>
                                            <div className="domain-card-main" style={{ display: 'flex', gap: '0.75rem', alignItems: 'center', flex: 1, minWidth: 0 }}>
                                                <Globe2 size={18} style={{ color: 'var(--text-secondary)', flexShrink: 0 }} />
                                                <div style={{ flex: 1, minWidth: 0 }}>
                                                    <h3 className="font-mono" style={{ fontSize: '15px', fontWeight: 600, margin: 0, marginBottom: '0.25rem', color: 'var(--text-primary)', wordBreak: 'break-all' }}>
                                                        {domain.name}
                                                    </h3>
                                                    <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', flexWrap: 'wrap' }}>
                                                        <span className="badge badge-neutral" style={{ gap: '0.25rem' }}>
                                                            <Server size={11} />
                                                            <span>{selectedAccount?.name}</span>
                                                        </span>
                                                        <span className={`badge ${domain.active ? 'badge-success' : 'badge-danger'}`}>
                                                            {domain.active ? t.ipv64.domains.active : t.ipv64.domains.inactive}
                                                        </span>
                                                        <span className="badge badge-neutral">
                                                            {domain.kind === 'own' ? t.ipv64.domains.kindOwn : t.ipv64.domains.kindDynDNS}
                                                        </span>
                                                        {domain.wildcard && (
                                                            <span className="badge badge-neutral">{t.ipv64.domains.wildcard}</span>
                                                        )}
                                                        <span className="badge badge-neutral" style={{ gap: '0.25rem' }}>
                                                            <Activity size={11} />
                                                            <span>{t.ipv64.domains.updates.replace('{count}', domain.update_count ?? 0)}</span>
                                                        </span>
                                                        {domain.updated_at && (
                                                            <span className="badge badge-neutral">{fmtDateTime(domain.updated_at)}</span>
                                                        )}
                                                        <span
                                                            className="badge"
                                                            style={{
                                                                gap: '0.25rem',
                                                                background: usesProvider ? 'rgba(0, 112, 243, 0.1)' : 'rgba(255, 140, 0, 0.1)',
                                                                color: usesProvider ? 'var(--accent-primary)' : '#ff8c42',
                                                                border: `1px solid ${usesProvider ? 'rgba(0, 112, 243, 0.2)' : 'rgba(255, 140, 0, 0.2)'}`,
                                                            }}
                                                            title={usesProvider ? t.ipv64.resolution.providerHint : t.ipv64.resolution.thirdPartyHint}
                                                        >
                                                            {usesProvider ? <ToggleRight size={12} /> : <ToggleLeft size={12} />}
                                                            {usesProvider ? t.ipv64.resolution.provider : t.ipv64.resolution.thirdParty}
                                                        </span>
                                                    </div>
                                                </div>
                                            </div>
                                            <div className="domain-card-actions" style={{ display: 'flex', gap: '0.5rem', flexShrink: 0 }} onClick={e => e.stopPropagation()}>
                                                <button
                                                    onClick={() => handleToggleResolution(domain)}
                                                    className="btn btn-secondary"
                                                    title={usesProvider ? t.ipv64.resolution.toggleToThirdParty : t.ipv64.resolution.toggleToProvider}
                                                    style={{ fontSize: '13px', padding: '0 10px', height: '32px', display: 'flex', alignItems: 'center', gap: '0.3rem' }}
                                                    disabled={togglingResolutionId === domain.name}
                                                >
                                                    {togglingResolutionId === domain.name
                                                        ? <Loader size={13} className="spin" style={{ animation: 'spin 1s linear infinite' }} />
                                                        : (usesProvider ? <ToggleLeft size={13} /> : <ToggleRight size={13} />)}
                                                    {usesProvider ? t.ipv64.resolution.thirdParty : t.ipv64.resolution.provider}
                                                </button>
                                                <button
                                                    onClick={() => openCfModal(domain)}
                                                    className="btn btn-secondary"
                                                    title={cfSupported ? t.ipv64.resolveToCF.button : t.ipv64.resolveToCF.notSupported}
                                                    style={{ fontSize: '13px', padding: '0 10px', height: '32px', display: 'flex', alignItems: 'center', gap: '0.3rem', opacity: cfSupported ? 1 : 0.55 }}
                                                    disabled={!cfSupported}
                                                >
                                                    <Cloud size={13} />
                                                    {t.ipv64.resolveToCF.button}
                                                </button>
                                                <Link
                                                    to={`/accounts/${selectedAccountId}/domains/${domain.name}/records`}
                                                    className="btn btn-secondary"
                                                    style={{ fontSize: '13px', padding: '0 10px', height: '32px', display: 'flex', alignItems: 'center', gap: '0.3rem' }}
                                                >
                                                    {t.ipv64.domains.manageRecords}
                                                    <ExternalLink size={13} />
                                                </Link>
                                                <button
                                                    onClick={() => setDeleteTarget(domain)}
                                                    className="btn btn-secondary"
                                                    title={t.ipv64.delete.button}
                                                    style={{ fontSize: '13px', padding: '0 10px', height: '32px', color: 'var(--danger)' }}
                                                >
                                                    <Trash2 size={13} />
                                                </button>
                                            </div>
                                        </div>
                                    </div>
                                );
                            })}
                            {filteredDomains.length === 0 && (
                                <div style={{ textAlign: 'center', padding: '4rem', color: 'var(--text-secondary)', border: '1px dashed var(--border-color)', borderRadius: 'var(--radius-md)' }}>
                                    {searchTerm ? t.common.noSearchResults : t.ipv64.domains.noDomains}
                                </div>
                            )}
                        </div>
                    )}
                </>
            )}

            <Modal isOpen={registerOpen} onClose={() => setRegisterOpen(false)} title={t.ipv64.register.title}>
                <form onSubmit={handleRegister}>
                    {registerError && (
                        <div style={{ backgroundColor: 'rgba(239, 68, 68, 0.1)', color: 'var(--danger)', padding: '0.75rem', borderRadius: 'var(--radius-md)', marginBottom: '1rem', fontSize: '0.875rem' }}>
                            {registerError}
                        </div>
                    )}
                    <div className="form-group" style={{ marginBottom: '1rem' }}>
                        <label className="form-label" style={{ fontSize: '0.85rem' }}>{t.ipv64.register.name}</label>
                        <input
                            type="text"
                            className="form-input"
                            placeholder={t.ipv64.register.namePlaceholder}
                            value={registerForm.name}
                            onChange={e => setRegisterForm(prev => ({ ...prev, name: e.target.value.toLowerCase() }))}
                            required
                            minLength={3}
                            maxLength={64}
                            style={{ height: '36px' }}
                        />
                        <div style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)', marginTop: '0.25rem' }}>
                            {t.ipv64.register.nameHint}
                        </div>
                    </div>
                    <div className="form-group" style={{ marginBottom: '1rem' }}>
                        <label className="form-label" style={{ fontSize: '0.85rem' }}>{t.ipv64.register.zone}</label>
                        <select
                            className="form-input"
                            value={registerForm.zone}
                            onChange={e => setRegisterForm(prev => ({ ...prev, zone: e.target.value }))}
                            required
                            disabled={zonesLoading || zones.length === 0}
                            style={{ height: '36px' }}
                        >
                            <option value="" disabled>{t.ipv64.register.zone}</option>
                            {zones.map(z => (
                                <option key={z.id} value={z.zone}>{z.zone}</option>
                            ))}
                        </select>
                        <div style={{ fontSize: '0.72rem', color: zones.length === 0 ? 'var(--danger)' : 'var(--text-tertiary)', marginTop: '0.25rem' }}>
                            {zones.length === 0 ? t.ipv64.register.noZones : t.ipv64.register.zoneHint}
                        </div>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.75rem', marginTop: '1.5rem' }}>
                        <button type="button" onClick={() => setRegisterOpen(false)} className="btn btn-ghost">{t.common.cancel}</button>
                        <button type="submit" className="btn btn-primary" disabled={registerSubmitting || zones.length === 0}>
                            {registerSubmitting ? <div className="spinner" style={{ width: '1rem', height: '1rem', borderWidth: '2px' }}></div> : t.ipv64.register.button}
                        </button>
                    </div>
                </form>
            </Modal>

            <Modal isOpen={cfModalOpen} onClose={() => !cfSubmitting && setCfModalOpen(false)} title={t.ipv64.resolveToCF.modalTitle}>
                <form onSubmit={handleResolveToCloudflare}>
                    <div style={{ marginBottom: '1rem' }}>
                        <p style={{ fontSize: '13px', color: 'var(--text-secondary)', marginBottom: '1rem', lineHeight: 1.5 }}>
                            {t.ipv64.resolveToCF.hint}
                        </p>
                        {cfTargetDomain && (
                            <div style={{ marginBottom: '1rem', padding: '0.6rem 1rem', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-color)', borderRadius: 'var(--radius-sm)', fontSize: '14px' }}>
                                <span className="font-mono" style={{ fontWeight: 600 }}>{cfTargetDomain.name}</span>
                            </div>
                        )}
                        <label style={{ display: 'block', fontSize: '13px', fontWeight: 500, marginBottom: '0.4rem', color: 'var(--text-secondary)' }}>
                            {t.ipv64.resolveToCF.selectAccount}
                        </label>
                        {cfAccounts.length === 0 ? (
                            <p style={{ fontSize: '13px', color: 'var(--danger)' }}>{t.ipv64.resolveToCF.noCFAccounts}</p>
                        ) : (
                            <select
                                className="form-input"
                                value={cfSelectedAccountId}
                                onChange={e => setCfSelectedAccountId(e.target.value)}
                                style={{ width: '100%', height: '38px' }}
                                disabled={cfSubmitting}
                            >
                                {cfAccounts.map(acc => (
                                    <option key={acc.id} value={acc.id}>{acc.name}</option>
                                ))}
                            </select>
                        )}
                    </div>
                    {cfError && (
                        <div style={{ color: 'var(--danger)', marginBottom: '1rem', fontSize: '13px' }}>{cfError}</div>
                    )}
                    <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end' }}>
                        <button type="button" onClick={() => setCfModalOpen(false)} className="btn btn-secondary" style={{ height: '38px', padding: '0 16px' }} disabled={cfSubmitting}>
                            {t.common.cancel}
                        </button>
                        <button type="submit" className="btn btn-primary" style={{ height: '38px', padding: '0 16px', display: 'flex', alignItems: 'center', gap: '0.4rem' }} disabled={cfSubmitting || cfAccounts.length === 0}>
                            {cfSubmitting ? <Loader size={14} className="spin" style={{ animation: 'spin 1s linear infinite' }} /> : <Cloud size={14} />}
                            {cfSubmitting ? t.ipv64.resolveToCF.submitting : t.ipv64.resolveToCF.submit}
                        </button>
                    </div>
                </form>
            </Modal>

            <ConfirmDialog
                isOpen={!!deleteTarget}
                onClose={() => setDeleteTarget(null)}
                onConfirm={handleDelete}
                title={t.ipv64.delete.confirmTitle}
                message={deleteTarget ? t.ipv64.delete.confirmMessage.replace('{name}', deleteTarget.name) : ''}
                confirmText={t.ipv64.delete.button}
                loading={deleting}
            />
        </div>
    );
};

export default IPv64;
