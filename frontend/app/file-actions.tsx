import { useRef, useState } from "react";
import {
  ArrowRight,
  ArrowLeft,
  LoaderCircle,
  Ellipsis,
  X,
  Pencil,
  Trash2,
  Copy,
  Info,
} from "lucide-react";
import { ControlledMenu, MenuItem, MenuDivider } from "@szhsin/react-menu";
import "@szhsin/react-menu/dist/index.css";
import { Dialog, Action } from "./controls";
import { Picker } from "./directory-picker";
import {
  destinationLabel,
  writeIssue,
  useFiles,
  type Place,
  type Source,
} from "./data";

export function CopyDialog({
  sources,
  initial,
  items,
  submit,
  close,
}: {
  sources: Source[];
  initial: Place;
  items: string[];
  submit: (p: Place) => Promise<void>;
  close: () => void;
}) {
  const [target, set] = useState(initial);
  const files = useFiles(target);
  const issue = writeIssue(sources.find((s) => s.id === target.sourceId));
  return (
    <Dialog title="选择复制目标" close={close}>
      <Action
        text="开始复制"
        disabled={!!issue || !files.isSuccess || !items.length}
        submit={() => submit(target)}
      >
        <p>
          {items[0]}
          {items.length > 1 ? " 等 " + items.length + " 项" : ""}
        </p>
        <strong className="target-path">
          {destinationLabel(target, sources)}
        </strong>
        <Picker options={sources} loc={target} change={set} />
        {issue ? (
          <small role="alert">{issue}</small>
        ) : (
          <small>保留来源文件，不覆盖目标中的同名文件。</small>
        )}
      </Action>
    </Dialog>
  );
}

export type MenuPoint = { x: number; y: number; trigger: HTMLElement };
export function menuAt(trigger: HTMLElement) {
  const rect = trigger.getBoundingClientRect();
  return { x: rect.left, y: rect.bottom, trigger };
}
export function FileActions({
  local,
  count,
  total,
  readOnly,
  destination,
  issue,
  sending,
  copy,
  open,
  cancel,
  menu,
  setMenu,
  copyPath,
}: {
  local: boolean;
  count: number;
  total: string;
  readOnly: boolean;
  destination: string;
  issue: string;
  sending: boolean;
  copy: () => void;
  open: (name: string) => void;
  cancel: () => void;
  menu?: MenuPoint;
  setMenu: (m?: MenuPoint) => void;
  copyPath: () => void;
}) {
  const targetRef = useRef<HTMLButtonElement>(null);
  function confirmCopy() {
    const target = targetRef.current;
    if (
      matchMedia("(max-width:760px)").matches ||
      (target && target.scrollWidth > target.clientWidth)
    )
      open("复制");
    else copy();
  }
  const verb = local ? "复制到云盘" : "复制到 NAS";
  const action = (
    <>
      {sending ? <LoaderCircle className="spin" /> : local && <ArrowLeft />}
      {verb}
      {!local && !sending && <ArrowRight />}
    </>
  );
  return (
    <div className="actions">
      <button title="取消选择" aria-label="取消选择" onClick={cancel}>
        <X />
      </button>
      <div className="selection">
        <strong>
          已选 {count} 项{total && " · " + total}
        </strong>
        <button
          ref={targetRef}
          title={issue || destination}
          onClick={() => open("复制")}
        >
          {issue || "目标 " + destination}
        </button>
      </div>
      <button
        className="primary"
        disabled={!!issue || sending}
        onClick={confirmCopy}
      >
        {action}
      </button>
      <button
        title="更多操作"
        aria-label="更多操作"
        aria-haspopup="menu"
        onClick={(e) => setMenu(menuAt(e.currentTarget))}
      >
        <Ellipsis />
      </button>
      {menu && (
        <ControlledMenu
          portal
          state="open"
          anchorPoint={menu}
          viewScroll="close"
          aria-label="文件操作"
          onClose={(e) => {
            setMenu();
            if (e.reason !== "blur")
              menu.trigger.focus({ preventScroll: true });
          }}
        >
          <MenuItem disabled={!!issue || sending} onClick={confirmCopy}>
            {action}
          </MenuItem>
          <MenuDivider />
          <MenuItem
            disabled={readOnly || count !== 1}
            onClick={() => open("重命名")}
          >
            <Pencil />
            重命名<kbd>F2</kbd>
          </MenuItem>
          <MenuItem disabled={count !== 1} onClick={copyPath}>
            <Copy />
            复制相对路径
          </MenuItem>
          <MenuItem disabled={count !== 1} onClick={() => open("属性")}>
            <Info />
            属性
          </MenuItem>
          <MenuDivider />
          <MenuItem
            className="red"
            disabled={readOnly}
            onClick={() => open("删除")}
          >
            <Trash2 />
            删除<kbd>Del</kbd>
          </MenuItem>
        </ControlledMenu>
      )}
    </div>
  );
}
