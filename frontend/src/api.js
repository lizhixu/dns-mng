// API Base URL - 直接访问后端
const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

// Get backend base URL (without /api suffix for DDNS)
export const getBackendBaseURL = () => {
    const apiBase = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';
    // Remove /api suffix if present
    return apiBase.replace(/\/api$/, '');
};

const getHeaders = () => {
    const token = localStorage.getItem('token');
    const headers = {
        'Content-Type': 'application/json',
    };
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    return headers;
};

const handleResponse = async (response) => {
    const contentType = response.headers.get('content-type');
    const isJson = contentType && contentType.includes('application/json');
    const data = isJson ? await response.json() : await response.text();

    if (!response.ok) {
        if (response.status === 401) {
            localStorage.removeItem('token');
            window.location.href = '/login';
        }
        const error = (data && data.error) || response.statusText;
        throw new Error(error);
    }
    return data;
};

export const api = {
    // Auth
    login: async (username, password) => {
        const response = await fetch(`${API_BASE}/auth/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password }),
        });
        return handleResponse(response);
    },

    register: async (username, password) => {
        const response = await fetch(`${API_BASE}/auth/register`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password }),
        });
        return handleResponse(response);
    },

    // User Profile
    getProfile: async () => {
        const response = await fetch(`${API_BASE}/user/profile`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    updatePassword: async (data) => {
        const response = await fetch(`${API_BASE}/user/password`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    // API Call Logs
    getAPICallLogs: async (page = 1, pageSize = 20) => {
        const response = await fetch(`${API_BASE}/api-logs?page=${page}&page_size=${pageSize}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Login Logs
    getLoginLogs: async (page = 1, pageSize = 20) => {
        const response = await fetch(`${API_BASE}/login-logs?page=${page}&page_size=${pageSize}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Scheduler Logs
    getSchedulerLogs: async (page = 1, pageSize = 20) => {
        const response = await fetch(`${API_BASE}/scheduler-logs?page=${page}&page_size=${pageSize}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    getSchedulerLogsByTask: async (taskName, page = 1, pageSize = 20) => {
        const response = await fetch(`${API_BASE}/scheduler-logs/${taskName}?page=${page}&page_size=${pageSize}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Providers
    getProviders: async () => {
        const response = await fetch(`${API_BASE}/providers`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Accounts
    getAccounts: async () => {
        const response = await fetch(`${API_BASE}/accounts`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    createAccount: async (data) => {
        const response = await fetch(`${API_BASE}/accounts`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    updateAccount: async (id, data) => {
        const response = await fetch(`${API_BASE}/accounts/${id}`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    deleteAccount: async (id) => {
        const response = await fetch(`${API_BASE}/accounts/${id}`, {
            method: 'DELETE',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // All Domains
    getAllDomains: async () => {
        const response = await fetch(`${API_BASE}/domains`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Refresh all domains from providers
    refreshAllDomains: async () => {
        const response = await fetch(`${API_BASE}/domains/refresh`, {
            headers: getHeaders(),
        });
        const data = await handleResponse(response);
        return data;
    },

    // Domains
    getDomains: async (accountId) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Refresh domains from provider
    refreshDomains: async (accountId) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/refresh`, {
            headers: getHeaders(),
        });
        const data = await handleResponse(response);
        // Return the full response object with domains, domains_to_delete, and cache_timestamp
        return data;
    },

    getDomain: async (accountId, domainId) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Records
    getRecords: async (accountId, domainId) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/records`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    createRecord: async (accountId, domainId, data) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/records`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    updateRecord: async (accountId, domainId, recordId, data) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/records/${recordId}`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    deleteRecord: async (accountId, domainId, recordId) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/records/${recordId}`, {
            method: 'DELETE',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // DNS Check
    checkDNS: async (data) => {
        const response = await fetch(`${API_BASE}/dns/check`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    // Domain Cache (renewal info)
    updateDomainCache: async (accountId, domainId, data) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/cache`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    // Batch update domain cache
    batchUpdateDomainCache: async (items) => {
        const response = await fetch(`${API_BASE}/cache/batch`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify({ items }),
        });
        return handleResponse(response);
    },

    // Batch delete domain cache
    batchDeleteDomainCache: async (items) => {
        const response = await fetch(`${API_BASE}/cache/batch`, {
            method: 'DELETE',
            headers: getHeaders(),
            body: JSON.stringify({ items }),
        });
        return handleResponse(response);
    },

    // Get cache statistics
    getCacheStats: async () => {
        const response = await fetch(`${API_BASE}/cache/stats`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Notification settings
    getNotificationSetting: async (accountId, domainId) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/notification`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    updateNotificationSetting: async (accountId, domainId, data) => {
        const response = await fetch(`${API_BASE}/accounts/${accountId}/domains/${domainId}/notification`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    getAllNotificationSettings: async () => {
        const response = await fetch(`${API_BASE}/notifications`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Message center
    getMessages: async (page = 1, pageSize = 20, unreadOnly = false) => {
        const params = new URLSearchParams();
        params.set('page', page);
        params.set('per_page', pageSize);
        if (unreadOnly) {
            params.set('unread_only', '1');
        }
        const response = await fetch(`${API_BASE}/messages?${params.toString()}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    getUnreadCount: async () => {
        const response = await fetch(`${API_BASE}/messages/unread-count`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    markMessageRead: async (id) => {
        const response = await fetch(`${API_BASE}/messages/${id}/read`, {
            method: 'PUT',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    markAllMessagesRead: async () => {
        const response = await fetch(`${API_BASE}/messages/read-all`, {
            method: 'PUT',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    deleteMessage: async (id) => {
        const response = await fetch(`${API_BASE}/messages/${id}`, {
            method: 'DELETE',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Email configuration
    getEmailConfig: async () => {
        const response = await fetch(`${API_BASE}/email/config`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    updateEmailConfig: async (data) => {
        const response = await fetch(`${API_BASE}/email/config`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    testEmailConfig: async () => {
        const response = await fetch(`${API_BASE}/email/test`, {
            method: 'POST',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Trigger manual scheduler check
    triggerSchedulerCheck: async () => {
        const response = await fetch(`${API_BASE}/scheduler/trigger`, {
            method: 'POST',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Batch soft delete domains
    batchSoftDeleteDomains: async (items) => {
        const response = await fetch(`${API_BASE}/domains/batch-soft-delete`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify({ items }),
        });
        return handleResponse(response);
    },

    // Batch restore domains
    batchRestoreDomains: async (items) => {
        const response = await fetch(`${API_BASE}/domains/batch-restore`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify({ items }),
        });
        return handleResponse(response);
    },

    // DDNS Token API (user-level, one token per user)
    getDDNSToken: async () => {
        const response = await fetch(`${API_BASE}/ddns-token`, {
            headers: getHeaders()
        });
        return handleResponse(response);
    },

    updateDDNSToken: async (data) => {
        const response = await fetch(`${API_BASE}/ddns-token`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data)
        });
        return handleResponse(response);
    },

    deleteDDNSToken: async () => {
        const response = await fetch(`${API_BASE}/ddns-token`, {
            method: 'DELETE',
            headers: getHeaders()
        });
        return handleResponse(response);
    },

    // Backup & Restore
    exportBackup: async (password = '') => {
        const response = await fetch(`${API_BASE}/backup/export`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify({ password }),
        });
        if (!response.ok) {
            if (response.status === 401) {
                localStorage.removeItem('token');
                window.location.href = '/login';
            }
            const contentType = response.headers.get('content-type') || '';
            const data = contentType.includes('application/json')
                ? await response.json().catch(() => ({}))
                : await response.text().catch(() => '');
            throw new Error((data && data.error) || data || response.statusText);
        }
        const disposition = response.headers.get('content-disposition') || '';
        const filenameMatch = disposition.match(/filename="?([^";]+)"?/i);
        const blob = await response.blob();
        return {
            blob,
            filename: filenameMatch?.[1] || `dns-mng-backup-${new Date().toISOString().slice(0, 10).replace(/-/g, '')}.json`,
        };
    },

    importBackup: async ({ password = '', overwrite = false, content }) => {
        const response = await fetch(`${API_BASE}/backup/import`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify({ password, overwrite, content }),
        });
        return handleResponse(response);
    },

    // CF Optimize (CDN优选)
    cfOptimizeCreate: async (data) => {
        const response = await fetch(`${API_BASE}/cf-optimize`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    cfOptimizeUpdate: async (id, data) => {
        const response = await fetch(`${API_BASE}/cf-optimize/${id}`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    cfOptimizeList: async () => {
        const response = await fetch(`${API_BASE}/cf-optimize`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    cfOptimizeRefresh: async (id) => {
        const response = await fetch(`${API_BASE}/cf-optimize/${id}/refresh`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    cfOptimizeDelete: async (id, cleanup = true) => {
        const response = await fetch(`${API_BASE}/cf-optimize/${id}?cleanup=${cleanup}`, {
            method: 'DELETE',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // DNSHE management
    dnsheGetAccounts: async () => {
        const response = await fetch(`${API_BASE}/dnshe/accounts`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    dnsheGetQuota: async (accountId) => {
        const response = await fetch(`${API_BASE}/dnshe/accounts/${accountId}/quota`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    dnsheRegister: async (accountId, data) => {
        const response = await fetch(`${API_BASE}/dnshe/accounts/${accountId}/register`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    dnsheDelete: async (accountId, data) => {
        const response = await fetch(`${API_BASE}/dnshe/accounts/${accountId}/delete`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    dnsheSetResolution: async (accountId, domainId, data) => {
        const response = await fetch(`${API_BASE}/dnshe/accounts/${accountId}/domains/${domainId}/resolution`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    dnsheResolveToCloudflare: async (accountId, domainId, data) => {
        const response = await fetch(`${API_BASE}/dnshe/accounts/${accountId}/domains/${domainId}/resolve-to-cloudflare`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    dnsheGetAutoRenew: async () => {
        const response = await fetch(`${API_BASE}/dnshe/auto-renew`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    dnsheUpdateAutoRenew: async (data) => {
        const response = await fetch(`${API_BASE}/dnshe/auto-renew`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    dnsheTriggerAutoRenew: async () => {
        const response = await fetch(`${API_BASE}/dnshe/auto-renew/trigger`, {
            method: 'POST',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // IPv64 management
    ipv64GetAccounts: async () => {
        const response = await fetch(`${API_BASE}/ipv64/accounts`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    ipv64GetAccountInfo: async (accountId) => {
        const response = await fetch(`${API_BASE}/ipv64/accounts/${accountId}/info`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    ipv64ListDomains: async (accountId) => {
        const response = await fetch(`${API_BASE}/ipv64/accounts/${accountId}/domains`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    ipv64CreateDomain: async (accountId, data) => {
        const response = await fetch(`${API_BASE}/ipv64/accounts/${accountId}/domains`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    ipv64DeleteDomain: async (accountId, domainName) => {
        const response = await fetch(`${API_BASE}/ipv64/accounts/${accountId}/domains/${encodeURIComponent(domainName)}`, {
            method: 'DELETE',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    ipv64SetResolution: async (accountId, domainName, data) => {
        const response = await fetch(`${API_BASE}/ipv64/accounts/${accountId}/domains/${encodeURIComponent(domainName)}/resolution`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    ipv64ResolveToCloudflare: async (accountId, domainName, data) => {
        const response = await fetch(`${API_BASE}/ipv64/accounts/${accountId}/domains/${encodeURIComponent(domainName)}/resolve-to-cloudflare`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    // Sanitized account list for dropdowns (no API keys)
    getAccountOptions: async () => {
        const response = await fetch(`${API_BASE}/accounts/options`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // Provider suffix settings (DNSHE / IPv64)
    getProviderZones: async (provider = '') => {
        const query = provider ? `?provider=${encodeURIComponent(provider)}` : '';
        const response = await fetch(`${API_BASE}/provider-zones${query}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    createProviderZone: async (data) => {
        const response = await fetch(`${API_BASE}/provider-zones`, {
            method: 'POST',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    updateProviderZone: async (id, data) => {
        const response = await fetch(`${API_BASE}/provider-zones/${id}`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    deleteProviderZone: async (id) => {
        const response = await fetch(`${API_BASE}/provider-zones/${id}`, {
            method: 'DELETE',
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    // WHOIS Lookup
    getWHOISConfig: async () => {
        const response = await fetch(`${API_BASE}/whois/config`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },

    updateWHOISConfig: async (data) => {
        const response = await fetch(`${API_BASE}/whois/config`, {
            method: 'PUT',
            headers: getHeaders(),
            body: JSON.stringify(data),
        });
        return handleResponse(response);
    },

    whoisQuery: async (domain) => {
        const response = await fetch(`${API_BASE}/whois/query?domain=${encodeURIComponent(domain)}`, {
            headers: getHeaders(),
        });
        return handleResponse(response);
    },
};
