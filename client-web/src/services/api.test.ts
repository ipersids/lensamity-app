// AI-generated: unit tests for getApiError.

import { AxiosError, AxiosHeaders, type InternalAxiosRequestConfig } from "axios";
import { describe, expect, it } from "vitest";
import { ERROR_MESSAGES } from "../constants/errorMessages";
import {
  ApiError,
  getApiError,
  getErrorMessage,
  getSupportErrorMessage,
  shouldRetryQuery,
} from "./api";

const GENERIC_ERROR = "Something went wrong. Try again.";

const config = { headers: new AxiosHeaders() } as InternalAxiosRequestConfig;

const httpError = (status: number, data: unknown, headers: Record<string, string> = {}) =>
  new AxiosError(
    "Request failed",
    "ERR_BAD_RESPONSE",
    config,
    {},
    {
      status,
      statusText: "",
      data,
      headers,
      config,
    },
  );

const body = (code: string, message: string) => ({ error: { code, message } });

describe("getApiError", () => {
  it("returns network_error when there is no response", () => {
    const err = new AxiosError("Network Error", "ERR_NETWORK", config, {});

    expect(getApiError(err)).toMatchObject({
      error: { code: "network_error", message: "Unable to reach the server. Try again." },
    });
  });

  it("uses the catalogue message for a known code", () => {
    const err = httpError(401, body("invalid_credentials", "invalid credentials"));

    expect(getApiError(err)).toMatchObject({
      status: 401,
      error: { code: "invalid_credentials", message: ERROR_MESSAGES.invalid_credentials },
    });
  });

  it("uses the server message for an unknown code", () => {
    const err = httpError(400, body("invalid_about", "About is too long."));

    expect(getApiError(err)).toMatchObject({
      status: 400,
      error: { code: "invalid_about", message: "About is too long." },
    });
  });

  it("falls back to generic text when the message is empty", () => {
    const err = httpError(500, body("internal_error", ""));

    expect(getApiError(err).error.message).toBe(GENERIC_ERROR);
  });

  it("ignores prototype keys as codes", () => {
    const err = httpError(400, body("constructor", "Bad request."));

    expect(getApiError(err).error.message).toBe("Bad request.");
  });

  it("returns http_<status> for a non-JSON body", () => {
    const err = httpError(502, "<html>Bad Gateway</html>");

    expect(getApiError(err)).toMatchObject({
      status: 502,
      error: { code: "http_502", message: GENERIC_ERROR },
    });
  });

  it("uses the message of a plain Error", () => {
    expect(getApiError(new Error("Choose an image."))).toMatchObject({
      error: { code: "unknown_error", message: "Choose an image." },
    });
  });

  it("uses generic text for a non-Error value", () => {
    expect(getApiError("boom")).toMatchObject({
      error: { code: "unknown_error", message: GENERIC_ERROR },
    });
  });

  it("returns an ApiError instance that keeps the cause", () => {
    const err = httpError(400, body("invalid_about", "About is too long."));
    const apiErr = getApiError(err);

    expect(apiErr).toBeInstanceOf(ApiError);
    expect(apiErr).toBeInstanceOf(Error);
    expect(apiErr.message).toBe("About is too long.");
    expect(apiErr.cause).toBe(err);
  });

  it("returns an ApiError unchanged", () => {
    const apiErr = getApiError(httpError(400, body("invalid_about", "About is too long.")));

    expect(getApiError(apiErr)).toBe(apiErr);
  });

  it("reads the request ID from the response", () => {
    const err = httpError(500, body("internal_error", "Internal error."), {
      "request-id": "req-1",
    });

    expect(getApiError(err).requestId).toBe("req-1");
  });
});

describe("getErrorMessage", () => {
  it("returns the user-facing message", () => {
    const err = httpError(401, body("invalid_credentials", "invalid credentials"));

    expect(getErrorMessage(err)).toBe(ERROR_MESSAGES.invalid_credentials);
  });
});

describe("getSupportErrorMessage", () => {
  it("adds the request ID when present", () => {
    const err = httpError(500, body("internal_error", "Internal error."), {
      "request-id": "req-1",
    });

    expect(getSupportErrorMessage(err)).toBe(
      "Error: Internal error. Contact us if the error occurs again. (ref: req-1)",
    );
  });

  it("omits the reference without a request ID", () => {
    expect(getSupportErrorMessage(new Error("Failed."))).toBe(
      "Error: Failed. Contact us if the error occurs again.",
    );
  });
});

describe("shouldRetryQuery", () => {
  it("does not retry 4xx responses", () => {
    expect(shouldRetryQuery(0, httpError(404, body("user_not_found", "User not found.")))).toBe(
      false,
    );
  });

  it("retries network errors", () => {
    expect(shouldRetryQuery(1, new AxiosError("Network Error", "ERR_NETWORK", config, {}))).toBe(
      true,
    );
  });
});
