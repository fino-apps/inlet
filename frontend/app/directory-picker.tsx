import { ChevronRight, Folder } from "lucide-react";
import { useRows } from "./virtual";
import {
  useFiles,
  root,
  child,
  shortSourceLabel,
  sourceLabel,
  type Place,
  type Source,
} from "./data";
import { Crumbs, State } from "./controls";
export function Picker({
  options,
  loc,
  change,
}: {
  options: Source[];
  loc: Place;
  change: (p: Place) => void;
}) {
  const files = useFiles(loc);
  const dirs = files.data?.filter((f) => f.directory);
  const rows = useRows(dirs?.length ?? 0, 38);
  return (
    <div className="picker">
      <select
        aria-label="数据源"
        title={
          options.find((s) => s.id === loc.sourceId)
            ? sourceLabel(options.find((s) => s.id === loc.sourceId)!)
            : undefined
        }
        value={loc.sourceId}
        onChange={(e) => change(root(e.target.value))}
      >
        {options.map((s) => (
          <option key={s.id} value={s.id}>
            {shortSourceLabel(s)}
          </option>
        ))}
      </select>
      <Crumbs loc={loc} change={change} />
      <div ref={rows.ref} key={loc.sourceId + ":" + loc.path}>
        {files.error || files.isPending ? (
          <State error={files.error} retry={files.refetch} />
        ) : dirs?.length ? (
          <div style={rows.style}>
            {rows.items.map(({ index, start }) => {
              const f = dirs[index];
              return (
                <button
                  type="button"
                  key={f.name}
                  title={f.name}
                  data-index={index}
                  style={{ position: "absolute", top: start, height: 38 }}
                  onKeyDown={(e) => {
                    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                      e.preventDefault();
                      rows.focus(
                        Math.min(
                          dirs.length - 1,
                          Math.max(0, index + (e.key === "ArrowDown" ? 1 : -1)),
                        ),
                      );
                    }
                  }}
                  onClick={() => change(child(loc, f.name))}
                >
                  <Folder />
                  <span className="dirname">{f.name}</span>
                  <ChevronRight />
                </button>
              );
            })}
          </div>
        ) : (
          <small>无子目录，使用当前目录</small>
        )}
      </div>
    </div>
  );
}
