export async function api(path, options = {}) {
  const response = await fetch(path, {
    credentials: "same-origin",
    ...options,
    headers: {
      "Content-Type": "application/json",
      "X-Workspace": "PermitGraph",
      ...options.headers,
    },
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });
  const value = await response.json();
  if (!response.ok) {
    const error = new Error(
      value.error || "The operation could not be completed",
    );
    error.status = response.status;
    throw error;
  }
  return value;
}
export const post = (path, body) => api(path, { method: "POST", body });
export const timeLabel = (value) =>
  new Date(value).toLocaleTimeString("en-GB", {
    timeZone: "UTC",
    hour12: false,
  });
