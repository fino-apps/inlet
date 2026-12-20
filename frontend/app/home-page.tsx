import { useRows } from "./virtual";
import { useMemo, useEffect, useRef, useState, type DragEvent } from "react";
import { Panel, PanelGroup, PanelResizeHandle } from "react-resizable-panels";
import {
  HardDrive,
  Cloud,
  RefreshCw,
  FolderPlus,
  Search,
  Folder,
  File,
  Trash2,
  Pencil,
  X,
  ArrowUpFromLine,
  ArrowDownToLine,
  ArrowUp,
  ArrowDown,
  LoaderCircle,
  FileImage,
  FileText,
  FileVideo,
} from "lucide-react";
import {
  api,
  child,
  label,
  permission,
  refresh,
  root,
  size,
  shortSourceLabel,
  sourceLabel,
  useFiles,
  type Entry,
  type Place,
  type Source,
} from "./data";
import { Action, askMessage, Crumbs, Dialog, State } from "./controls";

const collator = new Intl.Collator("zh", { numeric: true });
const mime = "application/x-inlet";
const columns = { name: "名称", size: "大小", modified: "修改时间" };
type Column = keyof typeof columns;
const fileIcon = (e: Entry) =>
  e.directory
    ? Folder
    : /\.(png|jpe?g|gif|webp)$/i.test(e.name)
      ? FileImage
      : /\.(mp4|mov|mkv)$/i.test(e.name)
        ? FileVideo
        : /\.(txt|pdf|docx?)$/i.test(e.name)
          ? FileText
          : File;

type Notify = (message: string, action?: "activity") => void;
type PaneProps = {
  local: boolean;
  loc: Place;
  change: (p: Place) => void;
  sources: Source[];
  opposite: Place;
  notify: Notify;
};
function Pane({ local, loc, change, sources, opposite, notify }: PaneProps) {
  const files = useFiles(loc);
  const readOnly =
    local &&
    sources.find((s) => s.id === loc.sourceId)?.access !== "read-write";
  const [query, filter] = useState(""),
    [sort, order] = useState<Column>("name"),
    [desc, reverse] = useState(false);
  const [selected, select] = useState<string[]>([]),
    anchor = useRef(-1);
  const [modal, open] = useState(""),
    [over, hover] = useState(""),
    [sending, send] = useState(false),
    [spinning, setSpinning] = useState(false),
    spinTimer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(spinTimer.current), []);

  const list = useMemo(
    () =>
      (files.data ?? [])
        .filter((f) => f.name.toLowerCase().includes(query.toLowerCase()))
        .sort(
          (a, b) =>
            Number(!!b.directory) - Number(!!a.directory) ||
            (desc ? -1 : 1) *
              (sort === "name"
                ? collator.compare(a.name, b.name)
                : Number(a[sort] || 0) - Number(b[sort] || 0)),
        ),
    [files.data, query, sort, desc],
  );
  const rows = useRows(list.length);
  const visible = useMemo(() => new Set(list.map((f) => f.name)), [list]);
  const chosen = selected.filter((n) => visible.has(n));
  const checkedNames = new Set(chosen);
  const destination = label(
    opposite,
    sources.find((s) => s.id === opposite.sourceId)?.name,
  );
  function pick(i: number, range: boolean, multi: boolean) {
    const name = list[i].name;
    if (range && anchor.current >= 0) {
      select(
        list
          .slice(Math.min(i, anchor.current), Math.max(i, anchor.current) + 1)
          .map((f) => f.name),
      );
      return;
    }
    anchor.current = i;
    select(
      multi
        ? chosen.includes(name)
          ? chosen.filter((n) => n !== name)
          : [...chosen, name]
        : [name],
    );
  }
  async function transfer(items: Place[], target: Place) {
    if (sending || !items.length) return;
    send(true);
    try {
      await api("enqueueTransfer", { sources: items, target });
      notify(items.length + " 项已加入传输", "activity");
      select([]);
    } catch (e) {
      notify(askMessage(e));
    } finally {
      send(false);
      refresh("jobs");
    }
  }
  function drop(target: Place) {
    return {
      onDragOver: (e: DragEvent) => {
        if (e.dataTransfer.types.includes(mime)) {
          e.preventDefault();
          e.stopPropagation();
          e.dataTransfer.dropEffect = "copy";
          hover(target.path);
        }
      },
      onDrop: (e: DragEvent) => {
        e.preventDefault();
        e.stopPropagation();
        hover("");
        const raw = e.dataTransfer.getData(mime);
        if (!raw) return;
        try {
          const items = JSON.parse(raw) as Place[];
          if (
            Array.isArray(items) &&
            items.every(
              (p) =>
                p?.sourceId === opposite.sourceId && typeof p.path === "string",
            )
          )
            void transfer(items, target);
        } catch {
          notify("拖放内容无效");
        }
      },
    };
  }
  const match = !!query;
  return (
    <section
      className={"pane " + (over === loc.path ? "drop" : "")}
      aria-label={local ? "NAS" : "云盘"}
      {...drop(loc)}
      onDragLeave={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node)) hover("");
      }}
    >
      <div className="tools">
        {local ? <HardDrive className="nas" /> : <Cloud className="cloud" />}
        <select
          aria-label={local ? "切换 NAS 目录" : "切换云盘"}
          title={
            sources.find((s) => s.id === loc.sourceId)
              ? sourceLabel(sources.find((s) => s.id === loc.sourceId)!)
              : undefined
          }
          value={loc.sourceId}
          onChange={(e) => change(root(e.target.value))}
        >
          {sources
            .filter((s) => !!s.path === local)
            .map((s) => (
              <option key={s.id} value={s.id}>
                {shortSourceLabel(s)}
              </option>
            ))}
        </select>
        <label className="search">
          <Search />
          <input
            type="search"
            aria-label="过滤当前目录"
            placeholder="搜索当前目录"
            value={query}
            onChange={(e) => {
              filter(e.target.value);
              select([]);
              anchor.current = -1;
            }}
          />
        </label>
        <button
          title="刷新"
          disabled={files.isFetching}
          onClick={() => {
            setSpinning(true);
            window.clearTimeout(spinTimer.current);
            spinTimer.current = window.setTimeout(() => setSpinning(false), 550);
            files.refetch();
            if (local) refresh("workspace");
          }}
        >
          <RefreshCw className={files.isFetching || spinning ? "spin" : ""} />
        </button>
        <button
          disabled={readOnly}
          title="新建文件夹"
          onClick={() => open("新建文件夹")}
        >
          <FolderPlus />
        </button>
      </div>
      <Crumbs loc={loc} change={change} />
      <div className="grid head">
        <input
          type="checkbox"
          aria-label="全选"
          checked={!!list.length && chosen.length === list.length}
          onChange={(e) =>
            select(e.target.checked ? list.map((f) => f.name) : [])
          }
        />
        {(Object.keys(columns) as Column[]).map((k) => (
          <button
            key={k}
            onClick={() => {
              reverse(k === sort && !desc);
              order(k);
              anchor.current = -1;
            }}
          >
            {columns[k]}
            {sort === k && (desc ? <ArrowDown /> : <ArrowUp />)}
          </button>
        ))}
      </div>
      <div
        className="rows"
        ref={rows.ref}
        role="listbox"
        aria-label="文件"
        aria-multiselectable
        onClick={(e) => {
          if (e.target === e.currentTarget) select([]);
        }}
      >
        {files.isPending ? (
          <State />
        ) : files.error ? (
          <>
            <State error={files.error} retry={files.refetch} />
            {local && <small>{permission}</small>}
          </>
        ) : !list.length ? (
          <div className="state" role="status">
            <span>{match ? "没有匹配的文件" : "此目录为空"}</span>
            {match && (
              <button
                className="outline"
                type="button"
                onClick={() => {
                  filter("");
                  select([]);
                  anchor.current = -1;
                }}
              >
                清空搜索
              </button>
            )}
          </div>
        ) : (
          <div
            style={rows.style}
            onClick={(e) => {
              if (e.target === e.currentTarget) select([]);
            }}
          >
            {rows.items.map(({ index: i, start }) => {
              const f = list[i];
              const Icon = fileIcon(f),
                checked = checkedNames.has(f.name),
                place = child(loc, f.name);
              return (
                <div
                  key={f.name}
                  data-index={i}
                  style={{ position: "absolute", width: "100%", top: start }}
                  aria-posinset={i + 1}
                  aria-setsize={list.length}
                  tabIndex={0}
                  role="option"
                  aria-selected={checked}
                  className={"grid row " + (over === place.path ? "drop" : "")}
                  draggable
                  {...(f.directory ? drop(place) : {})}
                  onDragStart={(e) => {
                    const names = checked ? chosen : [f.name];
                    select(names);
                    e.dataTransfer.effectAllowed = "copy";
                    e.dataTransfer.setData(
                      mime,
                      JSON.stringify(names.map((n) => child(loc, n))),
                    );
                  }}
                  onClick={(e) => pick(i, e.shiftKey, e.metaKey || e.ctrlKey)}
                  onDoubleClick={() => f.directory && change(place)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && f.directory) change(place);
                    if (e.key === "Backspace" && loc.path !== ".") {
                      e.preventDefault();
                      const parent =
                        loc.path.split("/").slice(0, -1).join("/") || ".";
                      change({ ...loc, path: parent });
                    }
                    if (e.key === "Escape") select([]);
                    if (e.key === " ") {
                      e.preventDefault();
                      pick(i, e.shiftKey, true);
                    }
                    if ((e.metaKey || e.ctrlKey) && e.key === "a") {
                      e.preventDefault();
                      select(list.map((x) => x.name));
                    }
                    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                      e.preventDefault();
                      const n = i + (e.key === "ArrowDown" ? 1 : -1);
                      if (list[n]) {
                        rows.focus(n);
                        pick(n, e.shiftKey, false);
                      }
                    }
                    if (!readOnly && e.key === "F2") {
                      select([f.name]);
                      open("重命名");
                    }
                    if (!readOnly && e.key === "Delete") {
                      if (!checked) select([f.name]);
                      open("删除");
                    }
                  }}
                >
                  <input
                    tabIndex={-1}
                    aria-label={"选择 " + f.name}
                    type="checkbox"
                    checked={checked}
                    readOnly
                    onClick={(e) => {
                      e.stopPropagation();
                      pick(i, e.shiftKey, true);
                    }}
                  />
                  <span className="filename" title={f.name}>
                    <Icon className={f.directory ? "folder" : ""} />
                    <span
                      onClick={(e) => {
                        if (
                          f.directory &&
                          matchMedia("(pointer:coarse)").matches
                        ) {
                          e.stopPropagation();
                          change(place);
                        }
                      }}
                    >
                      {f.name}
                    </span>
                  </span>
                  <span>{f.directory ? "—" : size(Number(f.size || 0))}</span>
                  <span>
                    {Number(f.modified) > 0
                      ? new Date(Number(f.modified) * 1000).toLocaleString(
                          "zh-CN",
                          {
                            month: "2-digit",
                            day: "2-digit",
                            hour: "2-digit",
                            minute: "2-digit",
                          },
                        )
                      : "—"}
                  </span>
                </div>
              );
            })}
          </div>
        )}
      </div>
      {chosen.length ? (
        <div className="actions">
          <button title="取消选择" onClick={() => select([])}>
            <X />
            {chosen.length}
          </button>
          <button
            className="primary"
            disabled={sending}
            title={"传输到 " + destination}
            onClick={() =>
              transfer(
                chosen.map((n) => child(loc, n)),
                opposite,
              )
            }
          >
            {sending ? (
              <LoaderCircle className="spin" />
            ) : local ? (
              <ArrowUpFromLine />
            ) : (
              <ArrowDownToLine />
            )}
            {local ? "上传" : "下载"}
          </button>
          <button
            title="重命名"
            disabled={readOnly || chosen.length !== 1}
            onClick={() => open("重命名")}
          >
            <Pencil />
          </button>
          <button
            disabled={readOnly}
            className="red"
            title="删除"
            onClick={() => open("删除")}
          >
            <Trash2 />
          </button>
        </div>
      ) : (
        <footer>
          {list.length} 项<span>{local ? "NAS" : "WebDAV"}</span>
        </footer>
      )}
      {modal && (
        <Dialog title={modal} close={() => open("")}>
          <Action
            text={modal === "删除" ? "永久删除" : "确定"}
            danger={modal === "删除"}
            submit={async (form) => {
              if (modal !== "新建文件夹" && !chosen.length)
                throw Error("所选项目已变更，请刷新后重试");
              const name = String(form.get("name") || "");
              if (
                modal !== "删除" &&
                (!name.trim() ||
                  [".", ".."].includes(name) ||
                  /[\\/]/.test(name))
              )
                throw Error("请输入不含路径分隔符的名称");
              try {
                if (modal === "新建文件夹")
                  await api("createFolder", { location: child(loc, name) });
                if (modal === "重命名")
                  await api("renameFile", {
                    location: child(loc, chosen[0]),
                    name,
                  });
                if (modal === "删除")
                  for (const n of chosen)
                    await api("deleteFile", { location: child(loc, n) });
                select([]);
                open("");
                notify(modal + "成功");
              } finally {
                refresh("files");
              }
            }}
          >
            {modal === "删除" ? (
              <p>
                永久删除「{chosen[0]}」
                {chosen.length > 1 ? "等 " + chosen.length + " 项" : ""}
                及其所有内容？此操作无法撤销。
              </p>
            ) : (
              <label>
                名称
                <input
                  required
                  autoFocus
                  name="name"
                  defaultValue={modal === "重命名" ? chosen[0] : ""}
                />
              </label>
            )}
          </Action>
        </Dialog>
      )}
    </section>
  );
}

export function Files({
  sources,
  notify,
}: {
  sources: Source[];
  notify: Notify;
}) {
  const [left, setLeft] = useState(root("")),
    [right, setRight] = useState(root(""));
  const [nas, show] = useState(true),
    [narrow, set] = useState(matchMedia("(max-width:760px)").matches);
  useEffect(() => {
    const q = matchMedia("(max-width:760px)"),
      listener = () => set(q.matches);
    q.addEventListener("change", listener);
    return () => q.removeEventListener("change", listener);
  }, []);
  const current = (p: Place, local: boolean) =>
    sources.some((s) => s.id === p.sourceId)
      ? p
      : root(sources.find((s) => !!s.path === local)!.id);
  const a = current(left, true),
    b = current(right, false);
  const pane = (local: boolean) => (
    <Pane
      key={JSON.stringify(local ? a : b)}
      {...{ sources, notify, local }}
      loc={local ? a : b}
      opposite={local ? b : a}
      change={local ? setLeft : setRight}
    />
  );
  return narrow ? (
    <main className="compact">
      <div className="tabs">
        <button aria-pressed={nas} onClick={() => show(true)}>
          NAS
        </button>
        <button aria-pressed={!nas} onClick={() => show(false)}>
          云盘
        </button>
      </div>
      {pane(nas)}
    </main>
  ) : (
    <main>
      <PanelGroup direction="horizontal" autoSaveId="inlet-width">
        <Panel minSize={32}>{pane(true)}</Panel>
        <PanelResizeHandle className="divider" />
        <Panel minSize={32}>{pane(false)}</Panel>
      </PanelGroup>
    </main>
  );
}
