import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { PodStatus } from '@/lib/api'

const STATUS_STYLES: Record<PodStatus, string> = {
  Running:
    'bg-green-100 text-green-800 border-green-300 dark:bg-green-950 dark:text-green-300 dark:border-green-800',
  Pending:
    'bg-yellow-100 text-yellow-800 border-yellow-300 dark:bg-yellow-950 dark:text-yellow-300 dark:border-yellow-800',
  Succeeded:
    'bg-blue-100 text-blue-800 border-blue-300 dark:bg-blue-950 dark:text-blue-300 dark:border-blue-800',
  Failed:
    'bg-red-100 text-red-800 border-red-300 dark:bg-red-950 dark:text-red-300 dark:border-red-800',
  Unknown:
    'bg-gray-100 text-gray-800 border-gray-300 dark:bg-gray-900 dark:text-gray-300 dark:border-gray-700',
}

export function PodStatusBadge({ status }: { status: PodStatus }) {
  return (
    <Badge variant="outline" className={cn(STATUS_STYLES[status])}>
      {status}
    </Badge>
  )
}
