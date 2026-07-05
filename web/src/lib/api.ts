// Typed client for the Statly server API. Same-origin; the session cookie is
// sent automatically. In dev, Vite proxies /api to the Go server.

export interface Admin {
  id: string;
  email: string;
}

export interface Device {
  id: string;
  name: string;
  kind: string;
  config: Record<string, boolean>;
  has_api_key: boolean;
  created_at: string;
  last_seen_at?: string | null;
}

export interface Overview {
  keys: number;
  clicks: number;
  app_seconds: number;
  site_seconds: number;
  avg_cpu: number;
}

export interface InputPoint {
  bucket: string;
  keys: number;
  clicks: number;
  scrolls: number;
}

export interface NameSeconds {
  name: string;
  seconds: number;
}

class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

async function req<T>(method: string, path: string, body?: unknown): Promise<T> {
  const resp = await fetch(path, {
    method,
    credentials: "include",
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!resp.ok) {
    let msg = resp.statusText;
    try {
      const j = await resp.json();
      if (j?.error) msg = j.error;
    } catch {}
    throw new ApiError(resp.status, msg);
  }
  if (resp.status === 204) return undefined as T;
  const text = await resp.text();
  return text ? (JSON.parse(text) as T) : (undefined as T);
}

function range(fromDaysAgo: number) {
  const to = new Date();
  const from = new Date(to.getTime() - fromDaysAgo * 86400_000);
  return `from=${from.toISOString()}&to=${to.toISOString()}`;
}

export const api = {
  isAuthError: (e: unknown) => e instanceof ApiError && e.status === 401,

  me: () => req<Admin>("GET", "/api/v1/auth/me"),
  login: (email: string, password: string) =>
    req<{ status: string }>("POST", "/api/v1/auth/login", { email, password }),
  logout: () => req<{ status: string }>("POST", "/api/v1/auth/logout"),

  devices: () => req<{ devices: Device[] }>("GET", "/api/v1/devices").then((r) => r.devices ?? []),
  createDevice: (name: string, kind: string) =>
    req<Device>("POST", "/api/v1/devices", { name, kind }),
  deleteDevice: (id: string) => req<unknown>("DELETE", `/api/v1/devices/${id}`),
  rotateKey: (id: string) =>
    req<{ api_key: string }>("POST", `/api/v1/devices/${id}/key`),
  setConfig: (id: string, config: Record<string, boolean>) =>
    req<unknown>("PUT", `/api/v1/devices/${id}/config`, config),

  overview: (days: number) => req<Overview>("GET", `/api/v1/stats/overview?${range(days)}`),
  inputSeries: (days: number, bucketMinutes: number) =>
    req<{ points: InputPoint[] }>(
      "GET",
      `/api/v1/stats/input?${range(days)}&bucket_minutes=${bucketMinutes}`,
    ).then((r) => r.points ?? []),
  topApps: (days: number, limit = 8) =>
    req<{ apps: NameSeconds[] }>("GET", `/api/v1/stats/top-apps?${range(days)}&limit=${limit}`).then(
      (r) => r.apps ?? [],
    ),
  topSites: (days: number, limit = 8) =>
    req<{ sites: NameSeconds[] }>(
      "GET",
      `/api/v1/stats/top-sites?${range(days)}&limit=${limit}`,
    ).then((r) => r.sites ?? []),
};
