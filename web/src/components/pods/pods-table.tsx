import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { PodStatusBadge } from '@/components/pods/pod-status-badge'
import type { Pod } from '@/lib/api'

interface PodsTableProps {
  pods: Pod[]
}

export function PodsTable({ pods }: PodsTableProps) {
  if (pods.length === 0) {
    return (
      <div className="flex items-center justify-center rounded-lg border border-dashed py-16 text-sm text-muted-foreground">
        Aucun pod dans le cluster.
      </div>
    )
  }

  return (
    <div className="rounded-lg border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Nom</TableHead>
            <TableHead>Namespace</TableHead>
            <TableHead>Image</TableHead>
            <TableHead>Statut</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {pods.map((pod) => (
            <TableRow key={`${pod.namespace}/${pod.name}`}>
              <TableCell className="font-medium">{pod.name}</TableCell>
              <TableCell>{pod.namespace}</TableCell>
              <TableCell className="font-mono text-sm">{pod.image}</TableCell>
              <TableCell>
                <PodStatusBadge status={pod.status} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
