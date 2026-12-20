import { useVirtualizer } from "@tanstack/react-virtual";
import { useRef } from "react";

export function useRows(count: number, height = 41) {
  const ref = useRef<HTMLDivElement>(null);
  const virtual = useVirtualizer({
    count,
    getScrollElement: () => ref.current,
    estimateSize: () => height,
    overscan: 8,
  });
  function focus(index: number) {
    virtual.scrollToIndex(index, { align: "auto" });
    requestAnimationFrame(() =>
      ref.current
        ?.querySelector<HTMLElement>('[data-index="' + index + '"]')
        ?.focus({ preventScroll: true }),
    );
  }
  return {
    ref,
    focus,
    items: virtual.getVirtualItems(),
    style: { height: virtual.getTotalSize(), position: "relative" as const },
  };
}
