import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { lazy, Suspense } from 'react';
import { AuthProvider } from './AuthContext';
import { LanguageProvider } from './LanguageContext';
import { ThemeProvider } from './ThemeContext';
import Layout from './components/Layout';
import Login from './pages/Login';
import Accounts from './pages/Accounts';
import AllDomains from './pages/AllDomains';
import Domains from './pages/Domains';
import Records from './pages/Records';
import Profile from './pages/Profile';
import APILogsManagement from './pages/APILogsManagement';
import EmailSettings from './pages/EmailSettings';
import Backup from './pages/Backup';
import CFOptimize from './pages/CFOptimize';
import Whois from './pages/Whois';
import Messages from './pages/Messages';

// The free-subdomain provider pages pull in extra icons and modals; loading
// them on demand keeps the initial bundle under the size warning threshold.
const DNSHE = lazy(() => import('./pages/DNSHE'));
const IPv64 = lazy(() => import('./pages/IPv64'));
const ProviderZones = lazy(() => import('./pages/ProviderZones'));

// Placeholder components until we implement them
const PrivateRoute = ({ children }) => {
  const token = localStorage.getItem('token');
  return token ? children : <Navigate to="/login" replace />;
};

function App() {
  return (
    <BrowserRouter>
      <ThemeProvider>
        <LanguageProvider>
          <AuthProvider>
            <Suspense fallback={<div style={{ textAlign: 'center', padding: '4rem' }}><div className="spinner" style={{ margin: '0 auto' }}></div></div>}>
              <Routes>
                <Route path="/login" element={<Login />} />

                <Route path="/" element={
                  <PrivateRoute>
                    <Layout />
                  </PrivateRoute>
                }>
                  <Route index element={<Navigate to="/domains" replace />} />
                  <Route path="domains" element={<AllDomains />} />
                  <Route path="dnshe" element={<DNSHE />} />
                  <Route path="ipv64" element={<IPv64 />} />
                  <Route path="provider-zones" element={<ProviderZones />} />
                  <Route path="accounts" element={<Accounts />} />
                  <Route path="accounts/:accountId/domains" element={<Domains />} />
                  <Route path="accounts/:accountId/domains/:domainId/records" element={<Records />} />
                  <Route path="profile" element={<Profile />} />
                  <Route path="logs" element={<APILogsManagement />} />
                  <Route path="messages" element={<Messages />} />
                  <Route path="email-settings" element={<EmailSettings />} />
                  <Route path="backup" element={<Backup />} />
                  <Route path="cf-optimize" element={<CFOptimize />} />
                  <Route path="whois" element={<Whois />} />
                </Route>
              </Routes>
            </Suspense>
          </AuthProvider>
        </LanguageProvider>
      </ThemeProvider>
    </BrowserRouter>
  );
}

export default App;
