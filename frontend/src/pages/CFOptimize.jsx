import { useState, useEffect, useCallback, useRef } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api';
import { Zap, RefreshCw, Trash2, AlertCircle, CheckCircle, Server, Edit } from 'lucide-react';
import Modal from '../components/Modal';
import ConfirmDialog from '../components/ConfirmDialog';
import { useLanguage } from '../LanguageContext';
import useMediaQuery from '../hooks/useMediaQuery';

const extractBaseIntermediatePrefix = (recordName, zoneName, cnameTarget) => {
    if (!recordName) return 'saas';
    let prefix = recordName;
    if (zoneName) {
        const zoneRegex = new RegExp('\\.?' + zoneName.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '$', 'i');
        prefix = prefix.replace(zoneRegex, '');
    } else {
        prefix = prefix.split('.')[0];
    }
    prefix = prefix.trim().toLowerCase();
    if (!prefix) return 'saas';

    const knownSegments = ['cloudflare-dl', 'cloudflare', 'cf'];
    if (cnameTarget) {
        const seg = cnameTarget.split('.')[0].trim().toLowerCase();
        if (seg && !knownSegments.includes(seg)) {
            knownSegments.push(seg);
        }
    }

    knownSegments.sort((a, b) => b.length - a.length);

    let changed = true;
    while (changed) {
        changed = false;
        for (const seg of knownSegments) {
            const target = seg + '-';
            if (prefix.startsWith(target)) {
                prefix = prefix.slice(target.length);
                changed = true;
                break;
            }
        }
    }

    prefix = prefix.replace(/^-+|-+$/g, '');
    return prefix || 'saas';
};

const CFOptimize = () => {
    const { t } = useLanguage();
    const isMobile = useMediaQuery('(max-width: 768px)');
    const fetchedRef = useRef(false);
    const [configs, setConfigs] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [success, setSuccess] = useState('');

    // Accounts & domains state
    const [cfAccounts, setCfAccounts] = useState([]);
    const [allAccounts, setAllAccounts] = useState([]);
    const [allDomains, setAllDomains] = useState([]);

    // External attachment state
    const [attachMode, setAttachMode] = useState('inzone');
    const [attachDomains, setAttachDomains] = useState([]);
    const [attachLoading, setAttachLoading] = useState(false);

    // Modal state
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editConfig, setEditConfig] = useState(null);
    const [formData, setFormData] = useState({
        account_id: '',
        zone_name: '',
        hostname: '',
        origin_ip: '',
        origin_type: 'A',
        cname_target: '',
        intermediate_prefix: 'saas',
        attach_account_id: '',
        attach_domain_id: '',
        attach_domain_name: '',
    });
    const [formError, setFormError] = useState('');
    const [submitting, setSubmitting] = useState(false);

    // Derived: filter zones by selected account
    const zones = formData.account_id
        ? allDomains.filter(d => String(d.account_id) === String(formData.account_id))
        : [];

    // CNAME target presets
    const cnamePresets = [
        { value: 'cloudflare.468123.xyz', label: 'cloudflare.468123.xyz', desc: t.cfOptimize.cnamePresets.cloudflare },
        { value: 'cf.468123.xyz', label: 'cf.468123.xyz', desc: t.cfOptimize.cnamePresets.cf },
        { value: 'cloudflare-dl.468123.xyz', label: 'cloudflare-dl.468123.xyz', desc: t.cfOptimize.cnamePresets.dl },
    ];
    const [cnameMode, setCnameMode] = useState('preset');

    // Delete confirmation
    const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
    const [deletingConfig, setDeletingConfig] = useState(null);
    const [deleting, setDeleting] = useState(false);

    // Refresh state
    const [refreshingId, setRefreshingId] = useState(null);

    // Load configs and CF accounts
    const loadData = useCallback(async () => {
        setLoading(true);
        try {
            const [configsData, accountsData, domainsRes] = await Promise.all([
                api.cfOptimizeList(),
                api.getAccountOptions(),
                api.getAllDomains(),
            ]);
            setConfigs(configsData);
            const cfOnly = accountsData.filter(a => a.provider_type === 'cloudflare');
            setCfAccounts(cfOnly);
            setAllAccounts(accountsData);
            setAllDomains(Array.isArray(domainsRes) ? domainsRes : (domainsRes.domains || []));
            setError('');
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        if (fetchedRef.current) return;
        fetchedRef.current = true;
        loadData();
    }, [loadData]);

    // Load the domain list of the selected external account on demand.
    useEffect(() => {
        if (attachMode !== 'external' || !formData.attach_account_id) {
            setAttachDomains([]);
            return;
        }
        let cancelled = false;
        setAttachLoading(true);
        api.getDomains(Number(formData.attach_account_id))
            .then(res => {
                if (cancelled) return;
                setAttachDomains(Array.isArray(res) ? res : (res.domains || []));
            })
            .catch(err => {
                if (cancelled) return;
                setAttachDomains([]);
                setFormError(err.message);
            })
            .finally(() => {
                if (!cancelled) setAttachLoading(false);
            });
        return () => { cancelled = true; };
    }, [attachMode, formData.attach_account_id]);

    const openModal = (config = null) => {
        if (config && config.id) {
            setEditConfig(config);
            setFormData({
                account_id: String(config.account_id),
                zone_name: config.zone_name,
                hostname: config.attach_account_id
                    ? config.custom_hostname
                    : (config.custom_hostname ? config.custom_hostname.split('.')[0] : ''),
                origin_ip: config.origin_ip,
                origin_type: (config.origin_type || 'A').toUpperCase(),
                cname_target: config.cname_target,
                intermediate_prefix: extractBaseIntermediatePrefix(config.intermediate_record_name, config.zone_name, config.cname_target),
                attach_account_id: config.attach_account_id ? String(config.attach_account_id) : '',
                attach_domain_id: config.attach_domain_id || '',
                attach_domain_name: config.attach_domain_name || '',
            });
            setAttachMode(config.attach_account_id ? 'external' : 'inzone');
            const isPreset = cnamePresets.some(p => p.value === config.cname_target);
            setCnameMode(isPreset ? 'preset' : 'custom');
        } else {
            setEditConfig(null);
            setFormData({
                account_id: '',
                zone_name: '',
                hostname: '',
                origin_ip: '',
                origin_type: 'A',
                cname_target: cnamePresets[0].value,
                intermediate_prefix: 'saas',
                attach_account_id: '',
                attach_domain_id: '',
                attach_domain_name: '',
            });
            setCnameMode('preset');
            setAttachMode('inzone');
        }
        setFormError('');
        setIsModalOpen(true);
    };

    const closeModal = () => {
        setIsModalOpen(false);
        setEditConfig(null);
        setFormError('');
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        const isExternal = attachMode === 'external';
        if (editConfig) {
            if (!formData.origin_ip) {
                setFormError(t.common.error);
                return;
            }
        } else {
            if (!formData.account_id || !formData.zone_name || !formData.origin_ip || (!isExternal && !formData.hostname)) {
                setFormError(t.common.error);
                return;
            }
            if (isExternal && (!formData.attach_account_id || !formData.attach_domain_id)) {
                setFormError(t.cfOptimize.form.attachRequired);
                return;
            }
        }
        setFormError('');
        setSubmitting(true);
        try {
            if (editConfig) {
                await api.cfOptimizeUpdate(editConfig.id, {
                    origin_ip: formData.origin_ip,
                    origin_type: formData.origin_type,
                    cname_target: formData.cname_target || undefined,
                    intermediate_prefix: formData.intermediate_prefix || undefined,
                });
                closeModal();
                setSuccess(t.cfOptimize.messages.updateSuccess || '更新成功');
            } else {
                await api.cfOptimizeCreate({
                    account_id: Number(formData.account_id),
                    zone_name: formData.zone_name,
                    hostname: formData.hostname || '@',
                    origin_ip: formData.origin_ip,
                    origin_type: formData.origin_type,
                    cname_target: formData.cname_target || undefined,
                    intermediate_prefix: formData.intermediate_prefix || undefined,
                    attach_account_id: isExternal ? Number(formData.attach_account_id) : undefined,
                    attach_domain_id: isExternal ? formData.attach_domain_id : undefined,
                    attach_domain_name: isExternal ? formData.attach_domain_name : undefined,
                });
                closeModal();
                setSuccess(t.cfOptimize.messages.createSuccess);
            }
            setTimeout(() => setSuccess(''), 3000);
            loadData();
        } catch (err) {
            setFormError(err.message);
        } finally {
            setSubmitting(false);
        }
    };

    const handleRefresh = async (id) => {
        setRefreshingId(id);
        try {
            const updated = await api.cfOptimizeRefresh(id);
            setConfigs(prev => prev.map(c => c.id === id ? { ...c, ...updated } : c));
        } catch (err) {
            setError(err.message);
        } finally {
            setRefreshingId(null);
        }
    };

    const handleDeleteClick = (config) => {
        setDeletingConfig(config);
        setShowDeleteConfirm(true);
    };

    const confirmDelete = async () => {
        if (!deletingConfig) return;
        setDeleting(true);
        try {
            await api.cfOptimizeDelete(deletingConfig.id, true);
            setConfigs(prev => prev.filter(c => c.id !== deletingConfig.id));
            setShowDeleteConfirm(false);
            setDeletingConfig(null);
        } catch (err) {
            setError(err.message);
        } finally {
            setDeleting(false);
        }
    };

    const getStatusBadge = (status) => {
        const s = (status || '').toLowerCase();
        if (s === 'active') return { className: 'badge badge-success', text: t.cfOptimize.status.active };
        if (s === 'pending' || s === 'initializing') return { className: 'badge badge-neutral', text: t.cfOptimize.status.pending };
        return { className: 'badge', text: status || t.cfOptimize.status.pending };
    };

    // Helper to find domain ID by account_id and zone_name
    const getDomainLink = (config) => {
        const domain = allDomains.find(d =>
            d.account_id === config.account_id && d.name === config.zone_name
        );
        if (domain) {
            return `/accounts/${config.account_id}/domains/${domain.id}/records`;
        }
        return null;
    };

    const getSSLBadge = (status) => {
        const s = (status || '').toLowerCase();
        if (s === 'active') return { className: 'badge badge-success', text: t.cfOptimize.sslStatus.active };
        if (s === 'pending' || s === 'initializing') return { className: 'badge badge-neutral', text: t.cfOptimize.sslStatus.pending };
        return { className: 'badge', text: status || t.cfOptimize.sslStatus.pending };
    };

    return (
        <div>
            {/* Header */}
            <div style={{ marginBottom: '1.5rem' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: '1rem' }}>
                    <div style={{ minWidth: 0, flex: 1 }}>
                        <h2 style={{ fontSize: '1.5rem', fontWeight: 'bold', letterSpacing: '-0.02em', margin: 0 }}>
                            {t.cfOptimize.title}
                        </h2>
                        <p style={{ color: 'var(--text-secondary)', fontSize: '13px', marginTop: '0.25rem', marginBottom: 0 }}>
                            {t.cfOptimize.subtitle}
                        </p>
                    </div>
                    <div style={{ display: 'flex', gap: '0.75rem' }}>
                        <button onClick={() => loadData()} className="btn btn-secondary" style={{ height: '34px', padding: '0 10px' }} title={t.common.refresh}>
                            <RefreshCw size={15} style={{ animation: loading ? 'spin 1s linear infinite' : 'none' }} />
                        </button>
                        <button onClick={() => openModal()} className="btn btn-primary" style={{ height: '34px', padding: '0 12px', display: 'flex', alignItems: 'center', gap: '6px' }}>
                            <Zap size={15} />
                            {t.cfOptimize.createButton}
                        </button>
                    </div>
                </div>
            </div>

            {/* Error */}
            {error && (
                <div style={{ color: 'var(--danger)', marginBottom: '1rem', padding: '0.75rem 1rem', backgroundColor: 'rgba(255, 0, 0, 0.05)', border: '1px solid rgba(255, 0, 0, 0.15)', borderRadius: 'var(--radius-sm)', fontSize: '14px', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    <AlertCircle size={16} />
                    {error}
                </div>
            )}

            {/* Success */}
            {success && (
                <div style={{ color: 'var(--success)', marginBottom: '1rem', padding: '0.75rem 1rem', backgroundColor: 'rgba(0, 224, 84, 0.05)', border: '1px solid rgba(0, 224, 84, 0.15)', borderRadius: 'var(--radius-sm)', fontSize: '14px', display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                    <CheckCircle size={16} />
                    {success}
                </div>
            )}

            {/* Loading */}
            {loading && !configs.length ? (
                <div style={{ textAlign: 'center', padding: '4rem' }}>
                    <div className="spinner" style={{ margin: '0 auto 1rem' }}></div>
                </div>
            ) : configs.length === 0 ? (
                /* Empty state */
                <div style={{ textAlign: 'center', padding: '4rem', color: 'var(--text-secondary)', border: '1px dashed var(--border-color)', borderRadius: 'var(--radius-md)' }}>
                    {t.cfOptimize.empty}
                </div>
            ) : isMobile ? (
                /* Mobile: Card layout */
                <div style={{ display: 'grid', gap: '0.75rem' }}>
                    {configs.map(config => {
                        const statusBadge = getStatusBadge(config.status);
                        const sslBadge = getSSLBadge(config.ssl_status);
                        return (
                            <div key={config.id} className="domain-list-card">
                                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: '1rem', marginBottom: '0.5rem' }}>
                                    <div style={{ display: 'flex', gap: '0.75rem', alignItems: 'center', flex: 1, minWidth: 0 }}>
                                        <Zap size={18} style={{ color: 'var(--text-secondary)', flexShrink: 0 }} />
                                        <div style={{ flex: 1, minWidth: 0 }}>
                                            <h3 className="font-mono" style={{ fontSize: '15px', fontWeight: '600', margin: 0, marginBottom: '0.25rem', color: 'var(--text-primary)', wordBreak: 'break-all' }}>
                                                {config.custom_hostname}
                                            </h3>
                                            <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', flexWrap: 'wrap' }}>
                                                <span className="badge badge-neutral" style={{ gap: '0.25rem' }}>
                                                    <Server size={11} />
                                                    {getDomainLink(config) ? (
                                                        <Link
                                                            to={getDomainLink(config)}
                                                            state={{ from: '/cf-optimize' }}
                                                            style={{ color: 'var(--text-primary)', textDecoration: 'none' }}
                                                        >
                                                            {config.zone_name}
                                                        </Link>
                                                    ) : (
                                                        <span>{config.zone_name}</span>
                                                    )}
                                                </span>
                                                <span className={statusBadge.className}>{statusBadge.text}</span>
                                                <span className={sslBadge.className}>{sslBadge.text}</span>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                                <div style={{ fontSize: '13px', color: 'var(--text-secondary)', display: 'flex', flexDirection: 'column', gap: '0.25rem', marginBottom: '0.75rem' }}>
                                    {config.attach_domain_name && (
                                        <span>{t.cfOptimize.table.attachVia}: <span className="font-mono">{config.attach_domain_name}</span></span>
                                    )}
                                    <span>{t.cfOptimize.table.originDomain || '源站域名'}: <span className="font-mono">{config.origin_record_name}</span></span>
                                    <span>{t.cfOptimize.table.originIP}: <span className="badge badge-neutral" style={{ fontSize: '10px', padding: '0 6px', marginRight: '4px' }}>{config.origin_type || 'A'}</span><span className="font-mono">{config.origin_ip}</span></span>
                                    <span>{t.cfOptimize.table.intermediateRecord}: <span className="font-mono">{config.intermediate_record_name}</span></span>
                                    <span>{t.cfOptimize.table.cnameTarget}: <span className="font-mono">{config.cname_target}</span></span>
                                </div>
                                <div style={{ display: 'flex', gap: '0.5rem' }}>
                                    <button
                                        className="btn btn-secondary"
                                        onClick={() => openModal(config)}
                                        style={{ fontSize: '13px', padding: '0 10px', height: '32px' }}
                                    >
                                        <Edit size={13} />
                                        {t.cfOptimize.actions.edit || '编辑'}
                                    </button>
                                    <button
                                        className="btn btn-secondary"
                                        onClick={() => handleRefresh(config.id)}
                                        disabled={refreshingId === config.id}
                                        style={{ fontSize: '13px', padding: '0 10px', height: '32px' }}
                                    >
                                        <RefreshCw size={13} style={{ animation: refreshingId === config.id ? 'spin 1s linear infinite' : 'none' }} />
                                        {t.cfOptimize.actions.refresh}
                                    </button>
                                    <button
                                        className="btn btn-ghost"
                                        onClick={() => handleDeleteClick(config)}
                                        style={{ fontSize: '13px', padding: '0 10px', height: '32px', color: 'var(--danger)' }}
                                    >
                                        <Trash2 size={13} />
                                        {t.cfOptimize.actions.delete}
                                    </button>
                                </div>
                            </div>
                        );
                    })}
                </div>
            ) : (
                /* Desktop: Table layout */
                <div className="domain-list-card" style={{ padding: 0, overflow: 'hidden' }}>
                    <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                        <thead>
                            <tr style={{ borderBottom: '1px solid var(--border-color)' }}>
                                <th style={{ padding: '12px 16px', textAlign: 'left', fontWeight: '600', fontSize: '13px', color: 'var(--text-secondary)' }}>{t.cfOptimize.table.customHostname}</th>
                                <th style={{ padding: '12px 16px', textAlign: 'left', fontWeight: '600', fontSize: '13px', color: 'var(--text-secondary)' }}>{t.cfOptimize.table.zone}</th>
                                <th style={{ padding: '12px 16px', textAlign: 'left', fontWeight: '600', fontSize: '13px', color: 'var(--text-secondary)' }}>{t.cfOptimize.table.originIP}</th>
                                <th style={{ padding: '12px 16px', textAlign: 'left', fontWeight: '600', fontSize: '13px', color: 'var(--text-secondary)' }}>{t.cfOptimize.table.cnameTarget}</th>
                                <th style={{ padding: '12px 16px', textAlign: 'left', fontWeight: '600', fontSize: '13px', color: 'var(--text-secondary)' }}>{t.cfOptimize.table.status}</th>
                                <th style={{ padding: '12px 16px', textAlign: 'left', fontWeight: '600', fontSize: '13px', color: 'var(--text-secondary)' }}>{t.cfOptimize.table.actions}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {configs.map((config, index) => {
                                const statusBadge = getStatusBadge(config.status);
                                const sslBadge = getSSLBadge(config.ssl_status);
                                const isLastRow = index === configs.length - 1;
                                return (
                                    <tr key={config.id} className={isLastRow ? 'cf-optimize-last-row' : ''}>
                                        <td style={{ padding: '12px 16px' }}>
                                            <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
                                                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                                                    <Zap size={14} style={{ color: 'var(--text-secondary)', flexShrink: 0 }} />
                                                    <span className="font-mono" style={{ fontSize: '14px', fontWeight: '500' }}>{config.custom_hostname}</span>
                                                </div>
                                                {config.attach_domain_name && (
                                                    <div style={{ fontSize: '11.5px', color: 'var(--text-tertiary)', paddingLeft: '22px' }}>
                                                        {t.cfOptimize.table.attachVia}: {config.attach_domain_name}
                                                    </div>
                                                )}
                                            </div>
                                        </td>
                                        <td style={{ padding: '12px 16px', fontSize: '14px' }}>
                                            {getDomainLink(config) ? (
                                                <Link
                                                    to={getDomainLink(config)}
                                                    state={{ from: '/cf-optimize' }}
                                                    style={{ color: 'var(--text-primary)', textDecoration: 'none' }}
                                                >
                                                    {config.zone_name}
                                                </Link>
                                            ) : (
                                                config.zone_name
                                            )}
                                        </td>
                                        <td style={{ padding: '12px 16px', fontSize: '14px' }}>
                                            <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
                                                <div style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
                                                    <span className="badge badge-neutral" style={{ fontSize: '10px', padding: '0 6px' }}>{config.origin_type || 'A'}</span>
                                                    <span className="font-mono">{config.origin_ip}</span>
                                                </div>
                                                <div className="font-mono" style={{ fontSize: '11.5px', color: 'var(--text-tertiary)' }}>
                                                    {config.origin_record_name}
                                                </div>
                                            </div>
                                        </td>
                                        <td style={{ padding: '12px 16px', fontSize: '14px' }}>
                                            <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
                                                <div className="font-mono" style={{ fontSize: '13px', color: 'var(--text-secondary)' }}>
                                                    {config.intermediate_record_name}
                                                </div>
                                                <div style={{ fontSize: '11px', color: 'var(--text-tertiary)' }}>{t.cfOptimize.table.pointsTo}:</div>
                                                <div className="font-mono" style={{ fontSize: '13px', fontWeight: '500' }}>
                                                    {config.cname_target}
                                                </div>
                                            </div>
                                        </td>
                                        <td style={{ padding: '12px 16px' }}>
                                            <div style={{ display: 'flex', gap: '6px', flexWrap: 'wrap' }}>
                                                <span className={statusBadge.className}>{statusBadge.text}</span>
                                                <span className={sslBadge.className}>{sslBadge.text}</span>
                                            </div>
                                        </td>
                                        <td style={{ padding: '12px 16px' }}>
                                            <div style={{ display: 'flex', gap: '4px' }}>
                                                <button
                                                    className="btn btn-ghost"
                                                    onClick={() => openModal(config)}
                                                    title={t.cfOptimize.actions.edit || '编辑'}
                                                    style={{ padding: '6px 8px' }}
                                                >
                                                    <Edit size={14} />
                                                </button>
                                                <button
                                                    className="btn btn-ghost"
                                                    onClick={() => handleRefresh(config.id)}
                                                    disabled={refreshingId === config.id}
                                                    title={t.cfOptimize.actions.refresh}
                                                    style={{ padding: '6px 8px' }}
                                                >
                                                    <RefreshCw size={14} style={{ animation: refreshingId === config.id ? 'spin 1s linear infinite' : 'none' }} />
                                                </button>
                                                <button
                                                    className="btn btn-ghost"
                                                    onClick={() => handleDeleteClick(config)}
                                                    title={t.cfOptimize.actions.delete}
                                                    style={{ padding: '6px 8px', color: 'var(--danger)' }}
                                                >
                                                    <Trash2 size={14} />
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}

            {/* Create/Edit Modal */}
            <Modal
                isOpen={isModalOpen}
                onClose={closeModal}
                title={editConfig ? (t.cfOptimize.editTitle || '编辑优选配置') : t.cfOptimize.createButton}
            >
                <form onSubmit={handleSubmit}>
                    {formError && (
                        <div style={{ backgroundColor: 'rgba(239, 68, 68, 0.1)', color: 'var(--danger)', padding: '0.75rem', borderRadius: 'var(--radius-md)', marginBottom: '1rem', fontSize: '0.875rem' }}>
                             {formError}
                        </div>
                    )}

                    {/* Account */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.account}</label>
                        <select
                            className="form-input"
                            value={formData.account_id}
                            onChange={e => setFormData(prev => ({ ...prev, account_id: e.target.value, zone_name: '' }))}
                            disabled={!!editConfig}
                        >
                            <option value="">{t.cfOptimize.form.accountPlaceholder}</option>
                            {cfAccounts.map(a => (
                                <option key={a.id} value={a.id}>{a.name}</option>
                            ))}
                        </select>
                        {cfAccounts.length === 0 && !loading && (
                            <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                                {t.cfOptimize.form.noCFAccount}
                            </span>
                        )}
                        {!editConfig && (
                            <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                                {t.cfOptimize.form.permissionHint}
                            </span>
                        )}
                    </div>

                    {/* Zone */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.zone}</label>
                        <select
                            className="form-input"
                            value={formData.zone_name}
                            onChange={e => setFormData(prev => ({ ...prev, zone_name: e.target.value }))}
                            disabled={!!editConfig || !formData.account_id}
                        >
                            <option value="">{t.cfOptimize.form.zonePlaceholder}</option>
                            {zones.map(z => (
                                <option key={z.id} value={z.name}>{z.name}</option>
                            ))}
                        </select>
                    </div>

                    {/* Access mode */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.accessMode}</label>
                        <select
                            className="form-input"
                            value={attachMode}
                            onChange={e => {
                                const mode = e.target.value;
                                setAttachMode(mode);
                                setFormData(prev => ({
                                    ...prev,
                                    hostname: '',
                                    attach_account_id: '',
                                    attach_domain_id: '',
                                    attach_domain_name: '',
                                }));
                            }}
                            disabled={!!editConfig}
                        >
                            <option value="inzone">{t.cfOptimize.form.accessModeInZone}</option>
                            <option value="external">{t.cfOptimize.form.accessModeExternal}</option>
                        </select>
                        <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                            {attachMode === 'external' ? t.cfOptimize.form.accessModeExternalHint : t.cfOptimize.form.accessModeInZoneHint}
                        </span>
                    </div>

                    {attachMode === 'external' ? (
                        <>
                            {/* External account */}
                            <div className="form-group">
                                <label className="form-label">{t.cfOptimize.form.attachAccount}</label>
                                <select
                                    className="form-input"
                                    value={formData.attach_account_id}
                                    onChange={e => setFormData(prev => ({
                                        ...prev,
                                        attach_account_id: e.target.value,
                                        attach_domain_id: '',
                                        attach_domain_name: '',
                                    }))}
                                    disabled={!!editConfig}
                                >
                                    <option value="">{t.cfOptimize.form.attachAccountPlaceholder}</option>
                                    {allAccounts.map(a => (
                                        <option key={a.id} value={a.id}>{a.name} · {a.provider_type}</option>
                                    ))}
                                </select>
                            </div>

                            {/* External domain */}
                            <div className="form-group">
                                <label className="form-label">{t.cfOptimize.form.attachDomain}</label>
                                <select
                                    className="form-input"
                                    value={formData.attach_domain_id}
                                    onChange={e => {
                                        const picked = attachDomains.find(d => String(d.id) === e.target.value);
                                        setFormData(prev => ({
                                            ...prev,
                                            attach_domain_id: e.target.value,
                                            attach_domain_name: picked ? picked.name : '',
                                        }));
                                    }}
                                    disabled={!!editConfig || !formData.attach_account_id}
                                >
                                    <option value="">
                                        {!formData.attach_account_id
                                            ? t.cfOptimize.form.attachDomainPlaceholder
                                            : attachLoading
                                                ? t.cfOptimize.form.attachDomainLoading
                                                : t.cfOptimize.form.attachDomainPlaceholder}
                                    </option>
                                    {formData.attach_domain_id
                                        && !attachDomains.some(d => String(d.id) === String(formData.attach_domain_id)) && (
                                            <option value={formData.attach_domain_id}>
                                                {formData.attach_domain_name || formData.attach_domain_id}
                                            </option>
                                        )}
                                    {attachDomains.map(d => (
                                        <option key={d.id} value={d.id}>{d.name}</option>
                                    ))}
                                </select>
                                <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                                    {t.cfOptimize.form.attachDomainHint}
                                </span>
                            </div>

                            {/* Hostname prefix for the external domain */}
                            <div className="form-group">
                                <label className="form-label">{t.cfOptimize.form.hostname}</label>
                                <input
                                    className="form-input"
                                    type="text"
                                    placeholder={t.cfOptimize.form.hostnameExternalPlaceholder}
                                    value={formData.hostname}
                                    onChange={e => setFormData(prev => ({ ...prev, hostname: e.target.value }))}
                                    disabled={!!editConfig}
                                />
                                <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                                    {t.cfOptimize.form.hostnameExternalHint}
                                </span>
                            </div>
                        </>
                    ) : (
                        /* Hostname inside the SaaS zone */
                        <div className="form-group">
                            <label className="form-label">{t.cfOptimize.form.hostname}</label>
                            <input
                                className="form-input"
                                type="text"
                                placeholder={t.cfOptimize.form.hostnamePlaceholder}
                                value={formData.hostname}
                                onChange={e => setFormData(prev => ({ ...prev, hostname: e.target.value }))}
                                disabled={!!editConfig}
                            />
                            {!editConfig && (
                                <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                                    {t.cfOptimize.form.hostnameHint}
                                </span>
                            )}
                        </div>
                    )}

                    {/* Intermediate Prefix */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.intermediatePrefix}</label>
                        <input
                            className="form-input"
                            type="text"
                            placeholder="e.g. saas"
                            value={formData.intermediate_prefix}
                            onChange={e => setFormData(prev => ({ ...prev, intermediate_prefix: e.target.value }))}
                        />
                        <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                            {t.cfOptimize.form.intermediatePrefixHint}
                        </span>
                    </div>

                    {/* Origin Record Type */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.originType}</label>
                        <select
                            className="form-input"
                            value={formData.origin_type}
                            onChange={e => setFormData(prev => ({ ...prev, origin_type: e.target.value, origin_ip: '' }))}
                        >
                            <option value="A">{t.cfOptimize.form.originTypeA}</option>
                            <option value="AAAA">{t.cfOptimize.form.originTypeAAAA}</option>
                            <option value="CNAME">{t.cfOptimize.form.originTypeCNAME}</option>
                        </select>
                        <span style={{ fontSize: '12px', color: 'var(--text-tertiary)', marginTop: '0.25rem', display: 'block' }}>
                            {t.cfOptimize.form.originTypeHint}
                        </span>
                    </div>

                    {/* Origin Value */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.originIP}</label>
                        <input
                            className="form-input"
                            type="text"
                            placeholder={
                                formData.origin_type === 'AAAA' ? t.cfOptimize.form.originIPPlaceholderIPv6
                                    : formData.origin_type === 'CNAME' ? t.cfOptimize.form.originIPPlaceholderCNAME
                                        : t.cfOptimize.form.originIPPlaceholder
                            }
                            value={formData.origin_ip}
                            onChange={e => setFormData(prev => ({ ...prev, origin_ip: e.target.value }))}
                        />
                    </div>

                    {/* CNAME Target */}
                    <div className="form-group">
                        <label className="form-label">{t.cfOptimize.form.cnameTarget}</label>
                        <select
                            className="form-input"
                            value={cnameMode === 'custom' ? '__custom__' : formData.cname_target}
                            onChange={e => {
                                if (e.target.value === '__custom__') {
                                    setCnameMode('custom');
                                    setFormData(prev => ({ ...prev, cname_target: '' }));
                                } else {
                                    setCnameMode('preset');
                                    setFormData(prev => ({ ...prev, cname_target: e.target.value }));
                                }
                            }}
                        >
                            {cnamePresets.map(p => (
                                <option key={p.value} value={p.value}>{p.label} — {p.desc}</option>
                            ))}
                            <option value="__custom__">{t.cfOptimize.form.cnameCustom}</option>
                        </select>
                        {cnameMode === 'custom' && (
                            <input
                                className="form-input"
                                type="text"
                                placeholder={t.cfOptimize.form.cnameTargetPlaceholder}
                                value={formData.cname_target}
                                onChange={e => setFormData(prev => ({ ...prev, cname_target: e.target.value }))}
                                style={{ marginTop: '0.5rem' }}
                            />
                        )}
                    </div>

                    {/* Actions */}
                    <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.75rem', marginTop: '2rem' }}>
                        <button type="button" onClick={closeModal} className="btn btn-ghost">{t.common.cancel}</button>
                        <button
                            type="submit"
                            className="btn btn-primary"
                            disabled={submitting || (editConfig
                                ? !formData.origin_ip
                                : (!formData.account_id || !formData.zone_name || !formData.origin_ip
                                    || (attachMode === 'inzone' && !formData.hostname)
                                    || (attachMode === 'external' && (!formData.attach_account_id || !formData.attach_domain_id))))}
                            style={{ display: 'flex', alignItems: 'center', gap: '6px' }}
                        >
                            {submitting ? <div className="spinner" style={{ width: '1rem', height: '1rem', borderWidth: '2px' }}></div> : <Zap size={14} />}
                            {editConfig ? (t.cfOptimize.actions.edit || '保存') : t.cfOptimize.createButton}
                        </button>
                    </div>
                </form>
            </Modal>

            {/* Delete Confirmation */}
            <ConfirmDialog
                isOpen={showDeleteConfirm}
                onClose={() => { setShowDeleteConfirm(false); setDeletingConfig(null); }}
                onConfirm={confirmDelete}
                title={t.cfOptimize.actions.deleteWithCleanup}
                message={deletingConfig ? `${t.cfOptimize.messages.confirmDelete}\n${t.cfOptimize.messages.confirmDeleteCleanup}\n\n${deletingConfig.custom_hostname}` : ''}
                confirmText={t.common.delete}
                loading={deleting}
                danger
            />
        </div>
    );
};

export default CFOptimize;
