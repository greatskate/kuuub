export type PodStatus = 'Pending' | 'Running' | 'Succeeded' | 'Failed' | 'Unknown'

export interface Pod {
  name: string
  namespace: string
  image: string
  status: PodStatus
}

export interface CreatePodInput {
  name: string
  namespace: string
  image: string
}

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

export async function listPods(): Promise<Pod[]> {
  const res = await fetch(`${API_URL}/pods`)
  if (!res.ok) {
    throw new Error(await res.text())
  }
  return res.json()
}

export async function createPod(input: CreatePodInput): Promise<Pod> {
  const res = await fetch(`${API_URL}/pods`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) {
    throw new Error(await res.text())
  }
  return res.json()
}
