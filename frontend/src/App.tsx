import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Layout from './components/Layout'
import Competitors from './pages/Competitors'
import Clients from './pages/Clients'
import Reports from './pages/Reports'
import Changes from './pages/Changes'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout><Navigate to="/competitors" replace /></Layout>} />
        <Route path="/competitors" element={<Layout><Competitors /></Layout>} />
        <Route path="/clients" element={<Layout><Clients /></Layout>} />
        <Route path="/reports" element={<Layout><Reports /></Layout>} />
        <Route path="/changes/:id" element={<Layout><Changes /></Layout>} />
        <Route path="*" element={<Navigate to="/competitors" replace />} />
      </Routes>
    </BrowserRouter>
  )
}