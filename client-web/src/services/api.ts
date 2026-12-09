import type { AxiosInstance } from "axios";
import axios from "axios";
import { ERROR_MESSAGES } from "../constants/errorMessages";

const baseURL = import.meta.env.VITE_BASE_API_URL ?? "";

// Default axios settings

axios.defaults.maxContentLength = 10 * 1024 * 1024;
axios.defaults.maxBodyLength = 10 * 1024 * 1024;
axios.defaults.withCredentials = true;
axios.defaults.redact = ["authorization", "password"];

// Auth axios instance to handle auth relaited requests

export const authApi: AxiosInstance = axios.create({
  baseURL,
  timeout: 20_000,
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
  },
  formDataHeaderPolicy: "content-only",
});

// Protected axios instance for cookie-authenticated requests.

export const internalApi: AxiosInstance = axios.create({
  baseURL,
  timeout: 20_000,
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
  },
});

// Helper function for extracting error message

type ApiErrorBody = {
  error: {
    code: string;
    message: string;
  };
};

type ApiErrorOptions = {
  status?: number;
  requestId?: string;
  cause?: unknown;
};

export class ApiError extends Error {
  readonly status?: number;
  readonly error: ApiErrorBody["error"];
  readonly requestId?: string;

  constructor(code: string, message: string, { status, requestId, cause }: ApiErrorOptions = {}) {
    super(message, { cause });
    this.name = "ApiError";
    this.status = status;
    this.error = { code, message };
    this.requestId = requestId;
  }
}

const isApiErrorBody = (value: unknown): value is ApiErrorBody => {
  if (!value || typeof value !== "object" || !("error" in value)) return false;

  const { error } = value;
  return (
    !!error &&
    typeof error === "object" &&
    "code" in error &&
    typeof error.code === "string" &&
    "message" in error &&
    typeof error.message === "string"
  );
};

const GENERIC_ERROR = "Something went wrong. Try again.";

const messageFor = (code: string, message: string): string => {
  if (Object.hasOwn(ERROR_MESSAGES, code)) return ERROR_MESSAGES[code];
  return message || GENERIC_ERROR;
};

export const getApiError = (error: unknown): ApiError => {
  if (error instanceof ApiError) return error;

  if (axios.isAxiosError(error)) {
    if (!error.response) {
      return new ApiError("network_error", "Unable to reach the server. Try again.", {
        cause: error,
      });
    }

    const { data, status, headers } = error.response;
    const requestIdHeader = headers?.["request-id"];
    const requestId = typeof requestIdHeader === "string" ? requestIdHeader : undefined;

    if (isApiErrorBody(data)) {
      const { code, message } = data.error;
      return new ApiError(code, messageFor(code, message), { status, requestId, cause: error });
    }

    return new ApiError(`http_${status}`, GENERIC_ERROR, { status, requestId, cause: error });
  }

  return new ApiError(
    "unknown_error",
    error instanceof Error && error.message ? error.message : GENERIC_ERROR,
    { cause: error },
  );
};

export const getErrorMessage = (error: unknown): string => getApiError(error).error.message;

export const getSupportErrorMessage = (error: unknown): string => {
  const { error: apiError, requestId } = getApiError(error);
  const reference = requestId ? ` (ref: ${requestId})` : "";
  return `Error: ${apiError.message} Contact us if the error occurs again.${reference}`;
};

const MAX_QUERY_RETRIES = 2;

export const shouldRetryQuery = (failureCount: number, error: unknown): boolean => {
  if (failureCount >= MAX_QUERY_RETRIES) return false;
  const { status } = getApiError(error);
  return status === undefined || status >= 500;
};

export const isNotFoundError = (error: unknown): boolean => {
  if (!error) return false;
  const { status, error: apiError } = getApiError(error);
  return status === 404 || apiError.code === "malformed_id";
};
