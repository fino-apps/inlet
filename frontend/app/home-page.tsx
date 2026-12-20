import { FileDrag, FileRow } from "./file-drag";
import { useDroppable } from "@dnd-kit/core";
import { useDirectory } from "./navigation";
import {
  CopyDialog,
  FileActions,
  menuAt,
  type MenuPoint,
} from "./file-actions";
import { useRows } from "./virtual";
import {
  useMemo,
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent as ReactPointerEvent,
} from "react";
import { Panel, PanelGroup, PanelResizeHandle } from "react-resizable-panels";
import {
  HardDrive,
  Cloud,
  RefreshCw,
  FolderPlus,
  Search,
  Folder,
  File,
  Ellipsis,
  ArrowLeft,
  ArrowRight,
  FolderOpen,
  FileArchive,
  Music,
  ArrowUp,
  ArrowDown,
  FileImage,
  FileText,
  FileVideo,
} from "lucide-react";
import {
  api,
  child,
  destinationLabel,
  writeIssue,
  permission,
  refresh,
  root,
  size,
  sourceName,
  sourceLabel,
  useFiles,
  type Entry,
  type Place,
  type Source,
} from "./data";
import { FileDialog } from "./file-dialog";
import { askMessage, Crumbs, State } from "./controls";

const collator = new Intl.Collator("zh", { numeric: true });
const columns = {
  name: "名称",
  size: "大小",
  type: "文件类型",
  modified: "修改时间",
};
type Column = keyof typeof columns;
type ResizableColumn = Exclude<Column, "name">;
const colWidthsKey = "inlet-col-widths";
const defaultColWidths: Record<ResizableColumn, number> = {
  size: 96,
  type: 104,
  modified: 128,
};
const minColWidth = 64;
const maxColWidth = 220;
function clampColWidth(v: number) {
  return Math.min(maxColWidth, Math.max(minColWidth, Math.round(v)));
}
function loadColWidths(): Record<ResizableColumn, number> {
  try {
    const raw = JSON.parse(localStorage.getItem(colWidthsKey) || "{}");
    return {
      size: clampColWidth(Number(raw.size) || defaultColWidths.size),
      type: clampColWidth(Number(raw.type) || defaultColWidths.type),
      modified: clampColWidth(
        Number(raw.modified) || defaultColWidths.modified,
      ),
    };
  } catch {
    return { ...defaultColWidths };
  }
}
function fileType(f: Entry) {
  if (f.directory) return "文件夹";
  const dot = f.name.lastIndexOf(".");
  if (dot > 0 && dot < f.name.length - 1) {
    return f.name.slice(dot + 1).toUpperCase();
  }
  return "文件";
}
function fileIcon(f: Entry) {
  if (f.directory) return Folder;
  if (/\.(png|jpe?g|gif|webp)$/i.test(f.name)) return FileImage;
  if (/\.(mp4|mov|mkv)$/i.test(f.name)) return FileVideo;
  if (/\.(txt|pdf|docx?)$/i.test(f.name)) return FileText;
  if (/\.(zip|rar|7z|gz|tar)$/i.test(f.name)) return FileArchive;
  if (/\.(mp3|wav|flac)$/i.test(f.name)) return Music;
  return File;
}

type Notify = (message: string, action?: "activity") => void;
type ColWidths = Record<ResizableColumn, number>;
type PaneProps = {
  local: boolean;
  directory: ReturnType<typeof useDirectory>;
  sources: Source[];
  opposite: Place;
  notify: Notify;
  active: boolean;
  activate: () => void;
  files: ReturnType<typeof useFiles>;
  targetError: boolean;
  colWidths: ColWidths;
  setColWidths: (update: (prev: ColWidths) => ColWidths) => void;
};
function Pane({
  local,
  directory,
  sources,
  opposite,
  notify,
  active,
  activate,
  files,
  targetError,
  colWidths,
  setColWidths,
}: PaneProps) {
  const { loc, change, back, forward } = directory;
  const source = sources.find((s) => s.id === loc.sourceId)!;
  const readOnly = !!writeIssue(source);
  const targetIssue =
    writeIssue(sources.find((s) => s.id === opposite.sourceId)) ||
    (targetError ? "目标目录不可用" : "");
  const [menu, setMenu] = useState<MenuPoint>();
  const [searching, search] = useState(false);
  const searchInput = useRef<HTMLInputElement>(null);
  const [focused, focus] = useState(0);
  const parent = () =>
    change({ ...loc, path: loc.path.split("/").slice(0, -1).join("/") || "." });
  const [query, filter] = useState(""),
    [sort, order] = useState<Column>("name"),
    [desc, reverse] = useState(false);
  const resizeCleanup = useRef<(() => void) | null>(null);
  useEffect(() => () => resizeCleanup.current?.(), []);
  function startResize(
    col: ResizableColumn,
    invert: boolean,
    e: ReactPointerEvent<HTMLSpanElement>,
  ) {
    e.preventDefault();
    e.stopPropagation();
    resizeCleanup.current?.();
    const startX = e.clientX;
    const startWidth = colWidths[col];
    document.body.classList.add("resizing-cols");
    const onMove = (ev: PointerEvent) => {
      const delta = (ev.clientX - startX) * (invert ? -1 : 1);
      setColWidths((prev) => ({
        ...prev,
        [col]: clampColWidth(startWidth + delta),
      }));
    };
    const cleanup = () => {
      document.body.classList.remove("resizing-cols");
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerup", cleanup);
      window.removeEventListener("pointercancel", cleanup);
      if (resizeCleanup.current === cleanup) resizeCleanup.current = null;
    };
    resizeCleanup.current = cleanup;
    window.addEventListener("pointermove", onMove);
    window.addEventListener("pointerup", cleanup);
    window.addEventListener("pointercancel", cleanup);
  }
  const [selected, select] = useState<string[]>([]),
    anchor = useRef(-1);
  const [modal, open] = useState(""),
    [sending, send] = useState(false),
    [spinning, setSpinning] = useState(false),
    spinTimer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(spinTimer.current), []);

  function updateQuery(value: string) {
    filter(value);
    select([]);
    anchor.current = -1;
    focus(0);
    rows.ref.current?.scrollTo(0, 0);
  }
  useEffect(() => {
    if (!active) return;
    const find = (e: KeyboardEvent) => {
      if (
        (e.metaKey || e.ctrlKey) &&
        e.key.toLowerCase() === "f" &&
        !e.shiftKey &&
        !document.querySelector("dialog[open]") &&
        rows.ref.current?.getClientRects().length &&
        document.activeElement !== searchInput.current
      ) {
        e.preventDefault();
        search(true);
        requestAnimationFrame(() => searchInput.current?.select());
      }
    };
    document.addEventListener("keydown", find);
    return () => document.removeEventListener("keydown", find);
  }, [active]);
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
                : sort === "type"
                  ? collator.compare(fileType(a), fileType(b)) ||
                    collator.compare(a.name, b.name)
                  : Number(a[sort] || 0) - Number(b[sort] || 0)),
        ),
    [files.data, query, sort, desc],
  );
  const rows = useRows(list.length, 40);
  const tabStop = rows.items.some((r) => r.index === focused)
    ? focused
    : rows.items[0]?.index;
  const visible = useMemo(() => new Map(list.map((f) => [f.name, f])), [list]);
  const chosen = files.error ? [] : selected.filter((n) => visible.has(n));
  if (files.isSuccess && chosen.length !== selected.length) select(chosen);
  const checkedNames = new Set(chosen);
  const destination = destinationLabel(opposite, sources);
  const selection = chosen.map((n) => visible.get(n)!);
  const total = selection.some((f) => f.directory)
    ? ""
    : size(selection.reduce((n, f) => n + Number(f.size || 0), 0));
  const copy = () => {
    void transfer(
      chosen.map((n) => child(loc, n)),
      opposite,
    ).catch((e) => notify(askMessage(e)));
  };
  function showMenu(point: MenuPoint, i: number) {
    if (!checkedNames.has(list[i].name)) pick(i, false, false);
    setMenu(point);
  }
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
    const issue = writeIssue(sources.find((s) => s.id === target.sourceId));
    if (issue) throw Error(issue);
    send(true);
    try {
      await api("enqueueTransfer", { sources: items, target });
      notify(
        items.length + " 项已加入传输 · " + destinationLabel(target, sources),
        "activity",
      );
      open("");
      select([]);
    } finally {
      send(false);
      refresh("jobs");
    }
  }
  const writable = !readOnly && files.isSuccess;
  const { setNodeRef, isOver } = useDroppable({
    id: loc.sourceId,
    disabled: !writable,
    data: { target: loc },
  });
  const match = !!query;
  return (
    <section
      className={"pane " + (isOver ? "drop" : "")}
      aria-label={local ? "NAS" : "云盘"}
      data-active={active}
      style={
        {
          "--col-size": colWidths.size + "px",
          "--col-type": colWidths.type + "px",
          "--col-modified": colWidths.modified + "px",
        } as CSSProperties
      }
      onFocusCapture={activate}
      onPointerDownCapture={activate}
      onKeyDown={(e) => {
        if (e.key === "Escape" && !menu && !modal) select([]);
      }}
      ref={setNodeRef}
    >
      <div className={"tools" + (searching ? " filtering" : "")}>
        <strong className="identity">
          {local ? <HardDrive className="nas" /> : <Cloud className="cloud" />}
          {local ? "NAS" : "云盘"}
        </strong>
        <select
          aria-label={local ? "切换 NAS 目录" : "切换云盘"}
          title={sourceLabel(source)}
          value={loc.sourceId}
          onChange={(e) => change(root(e.target.value))}
        >
          {sources
            .filter((s) => !!s.path === local)
            .map((s) => (
              <option key={s.id} value={s.id}>
                {sourceName(s)}
              </option>
            ))}
        </select>
        <button
          className="find"
          aria-pressed={match}
          aria-label="筛选当前目录"
          title={match ? "正在筛选 " + query : "筛选当前目录"}
          onClick={() => {
            search(true);
            requestAnimationFrame(() => searchInput.current?.focus());
          }}
        >
          <Search />
        </button>
        <label className="search">
          <Search />
          <input
            ref={searchInput}
            type="search"
            aria-label="筛选当前目录"
            placeholder="筛选当前目录"
            value={query}
            onChange={(e) => updateQuery(e.target.value)}
            onBlur={() => search(false)}
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                e.stopPropagation();
                updateQuery("");
                e.currentTarget.blur();
              }
            }}
          />
        </label>
        <button
          title="刷新"
          disabled={files.isFetching}
          onClick={() => {
            setSpinning(true);
            window.clearTimeout(spinTimer.current);
            spinTimer.current = window.setTimeout(
              () => setSpinning(false),
              550,
            );
            files.refetch();
            if (local) refresh("workspace");
          }}
        >
          <RefreshCw className={files.isFetching || spinning ? "spin" : ""} />
        </button>
        <button
          disabled={readOnly || !files.isSuccess}
          title="新建文件夹"
          onClick={() => open("新建文件夹")}
        >
          <FolderPlus />
        </button>
      </div>
      <div className="pathbar">
        <button title="后退" disabled={!back} onClick={back}>
          <ArrowLeft />
        </button>
        <button title="前进" disabled={!forward} onClick={forward}>
          <ArrowRight />
        </button>
        <button title="上级目录" disabled={loc.path === "."} onClick={parent}>
          <ArrowUp />
        </button>
        <Crumbs loc={loc} change={change} />
      </div>
      {!!chosen.length && (
        <FileActions
          local={local}
          count={chosen.length}
          total={total}
          readOnly={readOnly}
          destination={destination}
          issue={targetIssue}
          sending={sending}
          copy={copy}
          open={open}
          cancel={() => select([])}
          menu={menu}
          setMenu={setMenu}
          copyPath={async () => {
            try {
              await navigator.clipboard.writeText(child(loc, chosen[0]).path);
              notify("已复制相对路径");
            } catch {
              notify("无法访问剪贴板，请在属性中复制路径");
            }
          }}
        />
      )}
      <div className="grid head">
        <input
          type="checkbox"
          aria-label="全选"
          disabled={!list.length || !!files.error}
          ref={(el) => {
            if (el)
              el.indeterminate =
                chosen.length > 0 && chosen.length < list.length;
          }}
          checked={!!list.length && chosen.length === list.length}
          onChange={(e) =>
            select(e.target.checked ? list.map((f) => f.name) : [])
          }
        />
        {(Object.keys(columns) as Column[]).map((k) => {
          const isSorted = sort === k;
          const isDesc = isSorted ? desc : k === "size" || k === "modified";
          const targetCol: ResizableColumn = k === "name" ? "size" : k;
          const invert = k === "name";
          return (
            <div className="head-cell" key={k}>
              <button
                data-sorted={isSorted}
                aria-label={columns[k] + "排序"}
                onClick={() => {
                  if (isSorted) {
                    reverse(!desc);
                  } else {
                    order(k);
                    reverse(k === "size" || k === "modified");
                  }
                  anchor.current = -1;
                }}
              >
                <span>{columns[k]}</span>
                <svg
                  className={"sort-arrow" + (isDesc ? " desc" : "")}
                  viewBox="0 0 10 6"
                  aria-hidden="true"
                >
                  <path d="M5 0L10 6H0L5 0Z" fill="currentColor" />
                </svg>
              </button>
              <span
                className="col-resizer"
                role="separator"
                aria-orientation="vertical"
                aria-label={"调整" + columns[targetCol] + "列宽"}
                title="拖动调整列宽，双击恢复默认"
                onPointerDown={(e) => startResize(targetCol, invert, e)}
                onDoubleClick={() =>
                  setColWidths((prev) => ({
                    ...prev,
                    [targetCol]: defaultColWidths[targetCol],
                  }))
                }
              />
            </div>
          );
        })}
        <span />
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
            {loc.path !== "." && (
              <button
                className="outline"
                onClick={() => change(root(loc.sourceId))}
              >
                返回根目录
              </button>
            )}
          </>
        ) : !list.length ? (
          <div className="state" role="status">
            {match ? <Search /> : <FolderOpen />}
            <strong>{match ? "没有匹配的文件" : "此文件夹为空"}</strong>
            {match ? (
              <button className="link" onClick={() => updateQuery("")}>
                清除筛选
              </button>
            ) : readOnly ? (
              <small>{writeIssue(source)}</small>
            ) : (
              <>
                <small className="drag-tip">可从另一侧拖放文件到这里</small>
                <button className="link" onClick={() => open("新建文件夹")}>
                  <FolderPlus />
                  新建文件夹
                </button>
              </>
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
              const extension = f.directory
                ? ""
                : (f.name.match(/(?!^)\.[^.]{1,10}$/)?.[0] ?? "");
              const Icon = fileIcon(f),
                checked = checkedNames.has(f.name),
                place = child(loc, f.name);
              const names = checked ? chosen : [f.name];
              return (
                <FileRow
                  place={place}
                  canDrop={!!f.directory && writable}
                  selectItems={() => select(names)}
                  copyTo={(target) =>
                    void transfer(
                      names.map((n) => child(loc, n)),
                      target,
                    ).catch((e) => notify(askMessage(e)))
                  }
                  key={f.name}
                  data-index={i}
                  style={{ position: "absolute", width: "100%", top: start }}
                  aria-posinset={i + 1}
                  aria-setsize={list.length}
                  tabIndex={tabStop === i ? 0 : -1}
                  onFocus={() => focus(i)}
                  onContextMenu={(e) => {
                    e.preventDefault();
                    e.currentTarget.focus();
                    showMenu(
                      { x: e.clientX, y: e.clientY, trigger: e.currentTarget },
                      i,
                    );
                  }}
                  role="option"
                  aria-selected={checked}
                  onClick={(e) => pick(i, e.shiftKey, e.metaKey || e.ctrlKey)}
                  onDoubleClick={() => f.directory && change(place)}
                  onKeyDown={(e) => {
                    if (
                      e.key === "ContextMenu" ||
                      (e.shiftKey && e.key === "F10")
                    ) {
                      e.preventDefault();
                      showMenu(menuAt(e.currentTarget), i);
                    }
                    if (
                      e.key === "Enter" &&
                      e.target === e.currentTarget &&
                      f.directory
                    )
                      change(place);
                    if (e.key === "Backspace" && loc.path !== ".") {
                      e.preventDefault();
                      parent();
                    }

                    if (e.key === " " && e.target === e.currentTarget) {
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
                      {f.name.slice(0, f.name.length - extension.length)}
                    </span>
                    {extension && <i>{extension}</i>}
                  </span>
                  <span>{f.directory ? "—" : size(Number(f.size || 0))}</span>
                  <span title={fileType(f)}>{fileType(f)}</span>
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
                  <button
                    className="row-menu"
                    tabIndex={-1}
                    aria-label={"更多操作 " + f.name}
                    onDoubleClick={(e) => e.stopPropagation()}
                    onClick={(e) => {
                      e.stopPropagation();
                      showMenu(menuAt(e.currentTarget), i);
                    }}
                  >
                    <Ellipsis />
                  </button>
                </FileRow>
              );
            })}
          </div>
        )}
      </div>
      <footer>
        <span>
          {match
            ? "匹配 " + list.length + " / " + (files.data?.length ?? 0)
            : list.length}{" "}
          项
        </span>
        {chosen.length > 0 && loc.path !== "." && (
          <span className="dirname" title={loc.path}>
            /{loc.path}
          </span>
        )}
        <span>
          {files.error
            ? "目录不可用"
            : local
              ? writeIssue(source) || "可读写"
              : "WebDAV"}
        </span>
      </footer>
      {modal === "复制" ? (
        <CopyDialog
          sources={sources.filter((s) => !!s.path !== local)}
          initial={opposite}
          items={chosen}
          close={() => open("")}
          submit={(target) =>
            transfer(
              chosen.map((n) => child(loc, n)),
              target,
            )
          }
        />
      ) : (
        modal && (
          <FileDialog
            modal={modal}
            loc={loc}
            sources={sources}
            chosen={chosen}
            entry={selection[0]}
            total={total}
            close={() => open("")}
            clear={() => select([])}
            notify={notify}
          />
        )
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
  const left = useDirectory(sources, true),
    right = useDirectory(sources, false);
  const nasFiles = useFiles(left.loc),
    cloudFiles = useFiles(right.loc);
  const [nas, show] = useState(false);
  const [colWidths, setColWidths] = useState(loadColWidths);
  useEffect(() => {
    try {
      localStorage.setItem(colWidthsKey, JSON.stringify(colWidths));
    } catch {
      // Ignore storage errors in restricted contexts.
    }
  }, [colWidths]);
  const pane = (local: boolean) => (
    <Pane
      key={JSON.stringify((local ? left : right).loc)}
      local={local}
      directory={local ? left : right}
      opposite={(local ? right : left).loc}
      active={nas === local}
      activate={() => show(local)}
      sources={sources}
      notify={notify}
      files={local ? nasFiles : cloudFiles}
      targetError={!(local ? cloudFiles : nasFiles).isSuccess}
      colWidths={colWidths}
      setColWidths={setColWidths}
    />
  );
  return (
    <main className="browser">
      <div className="tabs">
        <button aria-pressed={!nas} onClick={() => show(false)}>
          云盘
        </button>
        <button aria-pressed={nas} onClick={() => show(true)}>
          NAS
        </button>
      </div>
      <FileDrag>
        <PanelGroup direction="horizontal" autoSaveId="inlet-width">
          <Panel className={nas ? "inactive" : "shown"} minSize={32}>
            {pane(false)}
          </Panel>
          <PanelResizeHandle className="divider" />
          <Panel className={nas ? "shown" : "inactive"} minSize={32}>
            {pane(true)}
          </Panel>
        </PanelGroup>
      </FileDrag>
    </main>
  );
}
