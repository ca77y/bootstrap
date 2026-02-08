export interface ApiError {
  error: string;
}

const configuredApiBaseUrl = import.meta.env.VITE_API_BASE_URL;
const defaultApiBaseUrl = "http://localhost:5000/api/v1";

const normalizedApiBaseUrl =
  typeof configuredApiBaseUrl === "string" && configuredApiBaseUrl.trim() !== ""
    ? configuredApiBaseUrl.trim()
    : defaultApiBaseUrl;

export const apiUrl = (path: string) => {
  const normalizedPath = path.startsWith("/") ? path : `/${path}`;
  return `${normalizedApiBaseUrl.replace(/\/+$/, "")}${normalizedPath}`;
};

export const getJson = async <T>(input: RequestInfo | URL, init?: RequestInit): Promise<T> => {
  const response = await fetch(input, init);

  if (!response.ok) {
    let message = `Request failed: ${response.status}`;
    try {
      const body = (await response.json()) as ApiError;
      if (typeof body.error === "string" && body.error.trim() !== "") {
        message = body.error;
      }
    } catch {
      // Keep fallback message when body is not JSON.
    }
    throw new Error(message);
  }

  return (await response.json()) as T;
};
