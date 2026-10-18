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

export interface BreakdownItem {
  property_value: string;
  count: number;
}

export interface RotateKeyResponse {
  project: Project;
  api_key: string;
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
  getProjects: (signal?: AbortSignal) =>
    request<Project[]>("/projects", { signal }),

  getProject: (id: string, signal?: AbortSignal) =>
    request<Project>(`/projects/${id}`, { signal }),

  createProject: (name: string) =>
    request<CreateProjectResponse>("/projects", {
      method: "POST",
      body: JSON.stringify({ name }),
    }),

  rotateKey: (projectId: string) =>
    request<RotateKeyResponse>(`/projects/${projectId}/rotate-key`, {
      method: "POST",
    }),

  getSummary: (projectId: string, from: string, to: string, signal?: AbortSignal) =>
    request<SummaryData>(
      `/projects/${projectId}/analytics/summary?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
      { signal }
    ),

  getTopEvents: (projectId: string, from: string, to: string, limit: number = 10, signal?: AbortSignal) =>
    request<TopEventsResponse | TopEventItem[]>(
      `/projects/${projectId}/analytics/top-events?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&limit=${limit}`,
      { signal }
    ),

  getVolume: (projectId: string, from: string, to: string, interval: string = "hour", signal?: AbortSignal) =>
    request<VolumeData>(
      `/projects/${projectId}/analytics/volume?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&interval=${interval}`,
      { signal }
    ),

  getFunnel: (projectId: string, from: string, to: string, steps: string[], signal?: AbortSignal) =>
    request<FunnelData>(
      `/projects/${projectId}/analytics/funnel?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&steps=${encodeURIComponent(steps.join(","))}`,
      { signal }
    ),

  getPropertyBreakdown: (
    projectId: string,
    eventName: string,
    property: string,
    from: string,
    to: string,
    limit: number = 10,
    signal?: AbortSignal
  ) =>
    request<BreakdownItem[]>(
      `/projects/${projectId}/analytics/breakdown?event_name=${encodeURIComponent(eventName)}&property=${encodeURIComponent(property)}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&limit=${limit}`,
      { signal }
    ),

  exportEventsCsv: async (projectId: string, from: string, to: string, signal?: AbortSignal): Promise<Blob> => {
    const res = await fetch(
      `${API_BASE_URL}/projects/${projectId}/export?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
      {
        credentials: "include",
        signal,
      }
    );
    if (!res.ok) {
      throw new Error(`Export failed: ${res.statusText}`);
    }
    return res.blob();
  },
};
