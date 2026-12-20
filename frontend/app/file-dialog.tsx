import { Action, Dialog } from "./controls";
import {
  api,
  child,
  destinationLabel,
  refresh,
  type Entry,
  type Place,
  type Source,
} from "./data";
export function FileDialog({
  modal,
  loc,
  sources,
  chosen,
  entry,
  total,
  close,
  clear,
  notify,
}: {
  modal: string;
  loc: Place;
  sources: Source[];
  chosen: string[];
  entry?: Entry;
  total: string;
  close: () => void;
  clear: () => void;
  notify: (msg: string) => void;
}) {
  if (modal === "属性")
    return (
      <Dialog title="属性" close={close}>
        <p>{destinationLabel(child(loc, chosen[0] || ""), sources)}</p>
        <p>{entry?.directory ? "文件夹" : total}</p>
        {entry && Number(entry.modified) > 0 && (
          <p>
            修改时间{" "}
            {new Date(Number(entry.modified) * 1000).toLocaleString("zh-CN")}
          </p>
        )}
      </Dialog>
    );
  return (
    <Dialog title={modal} close={close}>
      <Action
        text={modal === "删除" ? "永久删除" : "确定"}
        danger={modal === "删除"}
        submit={async (form) => {
          if (modal !== "新建文件夹" && !chosen.length)
            throw Error("所选项目已变更，请刷新后重试");
          const name = String(form.get("name") || "");
          if (
            modal !== "删除" &&
            (!name.trim() || [".", ".."].includes(name) || /[\\/]/.test(name))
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
            clear();
            close();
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
              data-initial-focus
              name="name"
              defaultValue={modal === "重命名" ? chosen[0] : ""}
            />
          </label>
        )}
      </Action>
    </Dialog>
  );
}
