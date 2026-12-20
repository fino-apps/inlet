import {
  useCallback,
  useState,
  type HTMLAttributes,
  type ReactNode,
} from "react";
import {
  DndContext,
  MouseSensor,
  useSensor,
  useSensors,
  useDraggable,
  useDroppable,
  pointerWithin,
  type CollisionDetection,
} from "@dnd-kit/core";
import type { Place } from "./data";

const dragHint = (target?: Place) =>
  target
    ? "复制到 " + (target.path === "." ? "根目录" : target.path)
    : "拖到另一侧目录以复制";
const targetUnderPointer: CollisionDetection = (args) => {
  const hits = pointerWithin(args).filter(
    (hit) =>
      hit.data?.droppableContainer.data.current?.target.sourceId !==
      args.active.data.current?.sourceId,
  );
  // A folder inside the destination pane takes precedence over its background.
  const hit =
    hits.find((h) => h.data?.droppableContainer.data.current?.folder) ??
    hits[0];
  return hit ? [hit] : [];
};

export function FileDrag({ children }: { children: ReactNode }) {
  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 4 } }),
  );
  const [hint, setHint] = useState("");
  return (
    <DndContext
      sensors={sensors}
      accessibility={{
        screenReaderInstructions: {
          draggable: "选中文件后，可使用复制按钮选择目标目录。",
        },
        announcements: {
          onDragStart: () => dragHint(),
          onDragOver: ({ over }) => dragHint(over?.data.current?.target),
          onDragCancel: () => "已取消拖放",
          onDragEnd: ({ over }) =>
            over ? dragHint(over.data.current?.target) : "已取消拖放",
        },
      }}
      collisionDetection={targetUnderPointer}
      onDragStart={({ active }) => {
        active.data.current?.selectItems();
        setHint(dragHint());
      }}
      onDragOver={({ over }) => setHint(dragHint(over?.data.current?.target))}
      onDragCancel={() => setHint("")}
      onDragEnd={({ active, over }) => {
        setHint("");
        const target = over?.data.current?.target;
        if (target && target.sourceId !== active.data.current?.sourceId)
          active.data.current?.copyTo(target);
      }}
    >
      {children}
      {hint && <div className="toast drag-hint">{hint}</div>}
    </DndContext>
  );
}

export function FileRow({
  place,
  canDrop,
  selectItems,
  copyTo,
  ...props
}: HTMLAttributes<HTMLDivElement> & {
  place: Place;
  canDrop: boolean;
  selectItems: () => void;
  copyTo: (target: Place) => void;
}) {
  const id = JSON.stringify(place);
  const { listeners, setNodeRef: drag } = useDraggable({
    id,
    data: { sourceId: place.sourceId, selectItems, copyTo },
  });
  const { isOver, setNodeRef: drop } = useDroppable({
    id,
    disabled: !canDrop,
    data: { target: place, folder: true },
  });
  const ref = useCallback(
    (el: HTMLDivElement | null) => {
      drag(el);
      drop(el);
    },
    [drag, drop],
  );
  return (
    <div
      {...props}
      ref={ref}
      className={"grid row" + (isOver ? " drop" : "")}
      onMouseDown={(e) => {
        if (!(e.target as Element).closest("button,input"))
          listeners?.onMouseDown(e);
      }}
    />
  );
}
