import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
})

// Competitors
export async function getCompetitors() {
  const res = await api.get('/competitors')
  return res.data
}

export async function createCompetitor(data: { name: string; website?: string; notes?: string }) {
  const res = await api.post('/competitors', data)
  return res.data
}

export async function getCompetitorChanges(id: number) {
  const res = await api.get(`/competitors/${id}/changes`)
  return res.data
}

// Clients
export async function getClients() {
  const res = await api.get('/clients')
  return res.data
}

export async function createClient(data: { name: string; industry?: string; notes?: string }) {
  const res = await api.post('/clients', data)
  return res.data
}

// Reports
export async function createReport(data: { competitor_id?: number; client_id?: number; content?: string }) {
  const res = await api.post('/reports', data)
  return res.data
}

export default api