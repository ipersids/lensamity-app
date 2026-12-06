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

authApi.interceptors.request.use((config) => {
  config.headers["Request-ID"] = crypto.randomUUID() || Date.now().toString(36);
  return config;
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

internalApi.interceptors.request.use((config) => {
  config.headers["Request-ID"] = crypto.randomUUID() || Date.now().toString(36);
  return config;
});

// Helper function for extracting error message

export type ApiError = {
  status?: number;
  error: {
    code: string;
    message: string;
  };
};

const isApiError = (value: unknown): value is ApiError => {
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

const SESSION_EXPIRED = "Your session has expired. Log in again to continue.";
const GENERIC_ERROR = "Something went wrong. Try again.";

const messageFor = (code: string, message: string): string => {
  if (Object.hasOwn(ERROR_MESSAGES, code)) return ERROR_MESSAGES[code];
  return message || GENERIC_ERROR;
};

export const getApiError = (error: unknown): ApiError => {
  if (axios.isAxiosError(error)) {
    if (!error.response) {
      return {
        error: {
          code: "network_error",
          message: "Unable to reach the server. Try again.",
        },
      };
    }

    const { data, status } = error.response;

    if (isApiError(data)) {
      const { code, message } = data.error;
      return {
        status,
        error: {
          code,
          message: code === "unauthorized" ? SESSION_EXPIRED : messageFor(code, message),
        },
      };
    }

    if (status === 401) {
      return {
        status,
        error: {
          code: "unauthorized",
          message: SESSION_EXPIRED,
        },
      };
    }

    return {
      status,
      error: {
        code: `http_${status}`,
        message: GENERIC_ERROR,
      },
    };
  }

  return {
    error: {
      code: "unknown_error",
      message: error instanceof Error && error.message ? error.message : GENERIC_ERROR,
    },
  };
};
