const API_BASE_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1";

export interface Project {
  id: string;
  name: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface CreateProjectResponse {
  project: Project;
  api_key: string;
}

export interface SummaryData {
  total_events: number;
  unique_distinct_ids: number;
}

export interface TopEventItem {
  event_name: string;
  count: number;
}

export interface TopEventsResponse {
  items: TopEventItem[];
}

export interface VolumePoint {
  timestamp: string;
  count: number;
}

export interface VolumeData {
  interval: string;
  points: VolumePoint[];
}

export interface FunnelStep {
  step: number;
  event_name: string;
  count: number;
  conversion_rate: number;
}

export interface FunnelData {
  steps: FunnelStep[];
}

export class ApiError extends Error {
  status: number;
  code?: string;

  constructor(status: number, message: string, code?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const url = `${API_BASE_URL}${path}`;
  const headers = new Headers(options.headers || {});
  if (!headers.has("Content-Type") && options.body && typeof options.body === "string") {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(url, {
    ...options,
    headers,
    credentials: "include", // send auth cookies to api
  });

  const contentType = res.headers.get("content-type") || "";
  let data: any = null;
  if (contentType.includes("application/json")) {
    data = await res.json();
  }

  if (!res.ok) {
    const errorMsg = data?.error?.message || data?.message || `Request failed with status ${res.status}`;
    const errorCode = data?.error?.code;
    throw new ApiError(res.status, errorMsg, errorCode);
  }

  return (data?.data !== undefined ? data.data : data) as T;
}

export const api = {
  getProjects: () => request<Project[]>("/projects"),
  getProject: (id: string) => request<Project>(`/projects/${id}`),
  createProject: (name: string) =>
    request<CreateProjectResponse>("/projects", {
      method: "POST",
      body: JSON.stringify({ name }),
    }),
  getSummary: (projectId: string, from: string, to: string) =>
    request<SummaryData>(
      `/projects/${projectId}/analytics/summary?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
    ),
  getTopEvents: (projectId: string, from: string, to: string, limit: number = 10) =>
    request<TopEventsResponse | TopEventItem[]>(
      `/projects/${projectId}/analytics/top-events?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&limit=${limit}`
    ),
  getVolume: (projectId: string, from: string, to: string, interval: string = "hour") =>
    request<VolumeData>(
      `/projects/${projectId}/analytics/volume?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&interval=${interval}`
    ),
  getFunnel: (projectId: string, from: string, to: string, steps: string[]) =>
    request<FunnelData>(
      `/projects/${projectId}/analytics/funnel?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&steps=${encodeURIComponent(steps.join(","))}`
    ),
};
