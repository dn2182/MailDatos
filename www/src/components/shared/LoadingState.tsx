export function LoadingState({ label = "Loading…" }: { label?: string }) {
  return (
    <div className="flex items-center justify-center p-8 text-sm text-fg-muted">
      {label}
    </div>
  );
}
