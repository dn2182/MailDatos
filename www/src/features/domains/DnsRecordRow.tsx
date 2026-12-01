import { Badge } from "@/components/ui/badge";
import { CopyField } from "@/components/shared/CopyField";
import { statusTone } from "@/lib/constants";
import type { DnsRecord } from "@/api/domains";

/** One required DNS record with copy-to-clipboard affordances for name + value. */
export function DnsRecordRow({ record }: { record: DnsRecord }) {
  return (
    <div className="space-y-2 border-b border-line/20 p-4 last:border-0">
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-sm font-medium text-fg">
          {record.record}
        </span>
        <Badge>{record.type}</Badge>
        {record.priority !== undefined && (
          <Badge variant="info">priority {record.priority}</Badge>
        )}
        <Badge variant={statusTone(record.status)} className="ml-auto">
          {record.status}
        </Badge>
      </div>
      <div className="grid gap-2">
        <div>
          <p className="mb-1 text-xs uppercase tracking-wide text-fg-subtle">
            Name / host
          </p>
          <CopyField value={record.name} />
        </div>
        <div>
          <p className="mb-1 text-xs uppercase tracking-wide text-fg-subtle">
            Value
          </p>
          <CopyField value={record.value} />
        </div>
      </div>
    </div>
  );
}
