import { Menu, MenuButton, MenuItem } from "@szhsin/react-menu";
import { useMutation } from "@tanstack/react-query";
import { Ellipsis } from "lucide-react";
import {
  Cloud,
  HardDrive,
  Plus,
  Pencil,
  RefreshCw,
  Trash2,
  Check,
  ArrowRightLeft,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import {
  api,
  root,
  shortSourceLabel,
  sourceLabel,
  permission,
  refresh,
  type Source,
  type Workspace,
} from "./data";
import { Action, Dialog } from "./controls";

function RootForm({ data, done }: { data: Workspace; done: () => void }) {
  const [spinning, setSpinning] = useState(false);
  const spinTimer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(spinTimer.current), []);
  const options = data.shares.filter(
    (p) => !data.sources.some((s) => s.path === p),
  );
  return (
    <Action
      text="添加目录"
      disabled={!options.length}
      submit={async (form) => {
        await api("saveRoot", { path: String(form.get("path")) });
        await refresh("workspace");
        done();
      }}
    >
      <label>
        NAS 共享目录
        <select name="path" required>
          {options.length ? (
            options.map((p) => <option key={p}>{p}</option>)
          ) : (
            <option value="">暂无可添加的共享目录</option>
          )}
        </select>
      </label>
      <small>{permission}</small>
      <button
        type="button"
        className="link"
        onClick={() => {
          setSpinning(true);
          window.clearTimeout(spinTimer.current);
          spinTimer.current = window.setTimeout(() => setSpinning(false), 550);
          void refresh("workspace");
        }}
      >
        <RefreshCw className={spinning ? "spin" : ""} />
        重新检测
      </button>
    </Action>
  );
}

function Connection({ source, done }: { source?: Source; done: () => void }) {
  return (
    <Action
      text="验证并保存"
      submit={async (form) => {
        await api("saveConnection", {
          id: source?.id,
          name: String(form.get("name")),
          url: String(form.get("url")),
          username: String(form.get("username")),
          password: String(form.get("password")),
        });
        await refresh("workspace");
        await refresh("files");
        done();
      }}
    >
      <label>
        连接名称
        <input
          name="name"
          required
          defaultValue={source?.name}
          placeholder="我的云盘"
        />
      </label>
      <label>
        完整 WebDAV 地址
        <input
          type="url"
          required
          name="url"
          defaultValue={source?.url}
          placeholder="https://cloud.example.com/dav/"
        />
      </label>
      <div className="pair">
        <label>
          用户名
          <input
            required
            name="username"
            autoComplete="username"
            defaultValue={source?.username}
          />
        </label>
        <label>
          密码
          <input
            type="password"
            name="password"
            required={!source}
            autoComplete="new-password"
            placeholder={source ? "留空保留原密码" : ""}
          />
        </label>
      </div>
      <small>
        建议使用 HTTPS。AList / OpenList
        出现重定向时，请检查存储的「本地代理」策略。
      </small>
    </Action>
  );
}

export function Setup({ data }: { data: Workspace }) {
  const nas = data.sources.find((s) => s.path);
  return (
    <main className="setup">
      <section>
        <div className="intro">
          <HardDrive />
          <ArrowRightLeft className="nudge-x" />
          <Cloud />
        </div>
        <h1>连接 NAS 与云盘</h1>
        <p>先选择共享目录，再验证 WebDAV 连接。</p>
        <div className="steps">
          <b>{nas ? <Check /> : "1"}</b>选择 NAS 目录
          <i />
          <b className={!nas ? "muted" : ""}>2</b>添加 WebDAV
        </div>
        {nas ? (
          <>
            <div className="chosen">
              <HardDrive />
              {sourceLabel(nas)}
            </div>
            <Connection done={() => {}} />
          </>
        ) : (
          <RootForm data={data} done={() => {}} />
        )}
      </section>
    </main>
  );
}

export function Settings({ data }: { data: Workspace; close: () => void }) {
  const [edit, setEdit] = useState<Source | "root" | "new" | null>(null);
  const [remove, setRemove] = useState<Source>();
  const done = () => {
    setEdit(null);
    setRemove(undefined);
  };
  if (remove) {
    return (
      <Action
        danger
        text="确认移除"
        submit={async () => {
          await api("removeSource", { id: remove.id });
          await refresh("workspace");
          done();
        }}
      >
        <p>移除「{remove.name}」？此操作会保留源文件。</p>
        <button type="button" className="outline" onClick={done}>
          取消
        </button>
      </Action>
    );
  }
  if (edit) {
    return (
      <div className="panel-subview">
        <button type="button" className="link" onClick={done}>
          ‹ 返回数据源
        </button>
        {edit === "root" ? (
          <RootForm data={data} done={done} />
        ) : (
          <Connection
            source={edit === "new" ? undefined : edit}
            done={done}
          />
        )}
      </div>
    );
  }
  return (
    <div className="panel-sections">
      {[true, false].map((local) => (
        <section key={String(local)}>
          <div className="line">
            <h3>{local ? "NAS 共享目录" : "WebDAV 连接"}</h3>
            <button
              className="outline head-action"
              onClick={() => setEdit(local ? "root" : "new")}
            >
              <Plus />
              添加
            </button>
          </div>
          {data.sources
            .filter((s) => !!s.path === local)
            .map((s) => (
              <SourceRow
                key={s.id}
                source={s}
                edit={() => setEdit(s)}
                remove={() => setRemove(s)}
              />
            ))}
          {local && (
            <details open={data.sources.some((s) => s.access === "denied")}>
              <summary>目录权限帮助</summary>
              <small>{permission}</small>
            </details>
          )}
        </section>
      ))}
    </div>
  );
}

function SourceRow({
  source,
  edit,
  remove,
}: {
  source: Source;
  edit: () => void;
  remove: () => void;
}) {
  const test = useMutation({
    mutationFn: () => api("listFiles", { location: root(source.id) }),
  });
  const accessLabel =
    source.access === "read-write"
      ? "可读写"
      : source.access === "read-only"
        ? "只读"
        : source.access === "denied"
          ? "无权访问"
          : "";
  const accessClass =
    source.access === "read-write"
      ? "done"
      : source.access === "denied"
        ? "failed"
        : "";
  const baseName = source.path
    ? source.path.split("/").filter(Boolean).at(-1) || source.name
    : source.name;
  return (
    <div className="item source-item">
      {source.path ? (
        <HardDrive className="nas" />
      ) : (
        <Cloud className="cloud" />
      )}
      <div className="source-meta">
        <div className="source-top">
          <strong className="truncate" title={sourceLabel(source)}>
            {baseName}
          </strong>
          {accessLabel && (
            <span className={"status-badge " + accessClass}>{accessLabel}</span>
          )}
        </div>
        <small className="truncate" title={source.path || source.url}>
          {source.path || source.url}
        </small>
        {test.isPending && <small role="status">正在读取根目录…</small>}
        {test.isSuccess && (
          <small role="status" className="done">
            根目录可访问
          </small>
        )}
        {test.error && <small role="alert">{test.error.message}</small>}
      </div>
      <Menu
        aria-label="数据源操作"
        align="end"
        menuButton={
          <MenuButton aria-label={shortSourceLabel(source) + " 更多操作"}>
            <Ellipsis />
          </MenuButton>
        }
      >
        <MenuItem disabled={test.isPending} onClick={() => test.mutate()}>
          <RefreshCw />
          {source.path ? "检查访问" : "测试连接"}
        </MenuItem>
        {!source.path && (
          <MenuItem onClick={edit}>
            <Pencil />
            编辑连接
          </MenuItem>
        )}
        <MenuItem className="red" onClick={remove}>
          <Trash2 />
          移除数据源
        </MenuItem>
      </Menu>
    </div>
  );
}
