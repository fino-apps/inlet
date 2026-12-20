import { QueryClient, useQuery } from "@tanstack/react-query";
import { apiRoutes, requestApi, type ApiRouteName } from "@/api";
import type { components } from "@/api/schema";

type Schema = components["schemas"];
export type Source = Required<
  Pick<Schema["inlet.v1.SourceView"], "id" | "name">
> &
  Schema["inlet.v1.SourceView"];
export type Place = Required<Schema["inlet.v1.Location"]>;
export type Entry = Schema["inlet.v1.FileView"] & { name: string };
export type Task = Required<Schema["inlet.v1.TaskView"]> & {
  source: Place;
  target: Place;
};
export type Job = Schema["inlet.v1.TransferView"] & {
  source: Place;
  target: Place;
  id: string;
  status: string;
};
export type Workspace = { sources: Source[]; tasks: Task[]; shares: string[] };
export const cache = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
});
type Input<K extends ApiRouteName> =
  Schema[`inlet.v1.${(typeof apiRoutes)[K]["rpc"]}Request`];
type Output<K extends ApiRouteName> = K extends "getWorkspace"
  ? Partial<Workspace>
  : K extends "listFiles"
    ? { files?: Entry[] }
    : K extends "listTransfers"
      ? JobPage
      : void;
export async function api<K extends ApiRouteName>(
  key: K,
  body: Input<K>,
  signal?: AbortSignal,
) {
  const headers = new Headers();
  if (import.meta.env.VITE_DSM_WINDOW === "on") {
    const desktop = window.parent as Window & {
      _S?: (key: string) => string;
      SYNO?: { SDS?: { Session?: { SynoToken?: string } } };
    };
    const token =
      desktop._S?.("SynoToken") || desktop.SYNO?.SDS?.Session?.SynoToken;
    if (!token) throw Error("请通过 HTTPS 登录 DSM，从主菜单打开 Inlet。");
    headers.set("X-Syno-Token", token);
    headers.set("X-Inlet-Request", "1");
  }
  try {
    return await requestApi<Output<K>>(apiRoutes[key], body, {
      headers,
      signal,
      redirect: "error",
      apiBase: location.origin,
    });
  } catch (e) {
    if (e instanceof Error && /^HTTP 40[13]/.test(e.message))
      throw Error("请检查 DSM 管理员权限并重新登录。");
    throw e;
  }
}
export const useWorkspace = () =>
  useQuery({
    queryKey: ["workspace"],
    queryFn: async () => ({
      sources: [],
      tasks: [],
      shares: [],
      ...(await api("getWorkspace", {})),
    }),
  });
export const useFiles = (location: Place) =>
  useQuery({
    queryKey: ["files", location],
    enabled: !!location.sourceId,
    queryFn: async ({ signal }) =>
      (await api("listFiles", { location }, signal)).files ?? [],
  });
export const active = (j: Job) => ["queued", "running"].includes(j.status);
type JobPage = Omit<
  Schema["inlet.v1.ListTransfersResponse"],
  "running" | "latestTasks" | "transfers"
> & {
  running?: Job;
  latestTasks?: Job[];
  transfers?: Job[];
};
export const useJobs = (before = "", taskId = "") =>
  useQuery({
    queryKey: ["jobs", before, taskId],
    queryFn: ({ signal }) =>
      api("listTransfers", { before, taskId, limit: 20 }, signal),
    refetchInterval: (q) =>
      q.state.data?.activeCount || q.state.data?.transfers?.some(active)
        ? 1000
        : 5000,
  });
const accessSuffix = (s: Source) =>
  s.access === "read-only"
    ? " · 只读"
    : s.access === "denied"
      ? " · 无权访问"
      : s.access === "read-write"
        ? " · 可读写"
        : "";
export const sourceLabel = (s: Source) => s.name + accessSuffix(s);
export const sourceName = (s: Source) =>
  s.path ? s.path.split("/").filter(Boolean).at(-1) || s.name : s.name;
export const shortSourceLabel = (s: Source) => sourceName(s) + accessSuffix(s);
export const destinationLabel = (loc: Place, sources: Source[]) => {
  const source = sources.find((s) => s.id === loc.sourceId);
  return label(loc, source && sourceName(source));
};
export const writeIssue = (source?: Source) =>
  !source
    ? "数据源已移除"
    : !source.path || source.access === "read-write"
      ? ""
      : source.access === "read-only"
        ? "NAS 目录只读"
        : "NAS 目录无写入权限";
export const refresh = (key: string) =>
  cache.invalidateQueries({ queryKey: [key] });
export const root = (sourceId: string): Place => ({ sourceId, path: "." });
export const child = (loc: Place, name: string) => ({
  ...loc,
  path: loc.path === "." ? name : loc.path + "/" + name,
});
export const label = (loc: Place, name?: string) =>
  (name || "已移除") + " / " + (loc.path === "." ? "" : loc.path);
export const size = (n: number) => {
  const unit = Math.min(
    4,
    Math.floor(Math.log(Math.max(1, n)) / Math.log(1024)),
  );
  return (
    (n / 1024 ** unit).toFixed(unit ? 1 : 0) +
    " " +
    ["B", "KB", "MB", "GB", "TB"][unit]
  );
};
export const permission =
  "目录不可见或无法写入？请在 DSM「控制面板 → 共享文件夹 → 编辑 → 权限」中选择「系统内部用户」，为 inlet 授予读写权限。";
