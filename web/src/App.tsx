import { useCallback, useEffect, useState } from 'react'
import { RefreshCw } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { CreatePodDialog } from '@/components/pods/create-pod-dialog'
import { PodsTable } from '@/components/pods/pods-table'
import { listPods } from '@/lib/api'
import type { Pod } from '@/lib/api'

function App() {
  const [pods, setPods] = useState<Pod[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchPods = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      setPods(await listPods())
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Une erreur est survenue'
      setError(message)
      toast.error(message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchPods()
  }, [fetchPods])

  return (
    <div className="mx-auto max-w-5xl px-6 py-10">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Pods</h1>
          <p className="text-sm text-muted-foreground">Cluster Kubernetes local (kind)</p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" size="icon" onClick={fetchPods} disabled={loading}>
            <RefreshCw className={loading ? 'animate-spin' : ''} />
          </Button>
          <CreatePodDialog onCreated={fetchPods} />
        </div>
      </div>

      {error && <p className="mb-4 text-sm text-destructive">{error}</p>}

      {loading ? (
        <div className="flex items-center justify-center py-16 text-sm text-muted-foreground">
          Chargement...
        </div>
      ) : (
        <PodsTable pods={pods} />
      )}
    </div>
  )
}

export default App
