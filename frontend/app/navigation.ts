import { useState } from "react";
import { root, type Place, type Source } from "./data";

export function useDirectory(sources: Source[], local: boolean) {
  const [history, set] = useState<{ entries: Place[]; index: number }>(() => ({
    entries: [root(sources.find((s) => !!s.path === local)!.id)],
    index: 0,
  }));
  const entries = history.entries.filter((p) =>
    sources.some((s) => s.id === p.sourceId),
  );
  const index = entries.indexOf(history.entries[history.index]);
  if (index !== history.index || entries.length !== history.entries.length) {
    if (!entries.length)
      entries.push(root(sources.find((s) => !!s.path === local)!.id));
    set({ entries, index: Math.max(index, 0) });
  }
  const loc = entries[Math.max(index, 0)];
  return {
    loc,
    back: index > 0 ? () => set({ entries, index: index - 1 }) : undefined,
    forward:
      index < entries.length - 1
        ? () => set({ entries, index: index + 1 })
        : undefined,
    change(next: Place) {
      if (loc.sourceId === next.sourceId && loc.path === next.path) return;
      const stack = [...entries.slice(0, index + 1), next].slice(-100);
      set({ entries: stack, index: stack.length - 1 });
    },
  };
}
