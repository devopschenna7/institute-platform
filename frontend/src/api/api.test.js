import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import {
  register,
  login,
  logout,
  getMe,
  getCourses,
  getCourseBySlug,
  getDashboard,
  createRegistration,
  getMyRegistrations,
} from "./api";

function jsonResponse(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function textResponse(body, status) {
  return new Response(body, { status });
}

let fetchMock;

beforeEach(() => {
  fetchMock = vi.fn();
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("register", () => {
  it("posts snake_case credentials and returns the body", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ message: "ok" }, 201));

    const data = await register("S1", "a@b.c", "pw");

    expect(data).toEqual({ message: "ok" });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/v1/auth/register");
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("include");
    expect(JSON.parse(init.body)).toEqual({
      student_code: "S1",
      email: "a@b.c",
      password: "pw",
    });
  });

  it("surfaces the server message on failure", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ message: "nope" }, 400));
    await expect(register("S1", "a@b.c", "pw")).rejects.toThrow("nope");
  });

  it("falls back to a default message when the body is not JSON", async () => {
    fetchMock.mockResolvedValue(textResponse("boom", 500));
    await expect(register("S1", "a@b.c", "pw")).rejects.toThrow(
      "Registration failed"
    );
  });
});

describe("login", () => {
  it("posts email and password", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ message: "login successful" }));

    await expect(login("a@b.c", "pw")).resolves.toEqual({
      message: "login successful",
    });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/v1/auth/login");
    expect(init.credentials).toBe("include");
    expect(JSON.parse(init.body)).toEqual({ email: "a@b.c", password: "pw" });
  });

  it("throws a default message on a plain-text error", async () => {
    fetchMock.mockResolvedValue(
      textResponse("invalid email or password", 401)
    );
    await expect(login("a@b.c", "bad")).rejects.toThrow("Login failed");
  });

  it("uses the message field when the server returns one", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ message: "locked" }, 403));
    await expect(login("a@b.c", "bad")).rejects.toThrow("locked");
  });
});

describe("logout and getMe", () => {
  it("logout posts and returns json", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ message: "logout successful" }));
    await expect(logout()).resolves.toEqual({ message: "logout successful" });
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/auth/logout");
    expect(fetchMock.mock.calls[0][1].method).toBe("POST");
  });

  it("logout throws on failure", async () => {
    fetchMock.mockResolvedValue(textResponse("", 500));
    await expect(logout()).rejects.toThrow("Logout failed");
  });

  it("getMe returns the student id", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ student_id: 4 }));
    await expect(getMe()).resolves.toEqual({ student_id: 4 });
    expect(fetchMock.mock.calls[0][1].credentials).toBe("include");
  });

  it("getMe throws when unauthenticated", async () => {
    fetchMock.mockResolvedValue(textResponse("authentication required", 401));
    await expect(getMe()).rejects.toThrow("Not authenticated");
  });
});

describe("courses", () => {
  it("getCourses returns the list", async () => {
    const list = [{ id: 1, slug: "go" }];
    fetchMock.mockResolvedValue(jsonResponse(list));
    await expect(getCourses()).resolves.toEqual(list);
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/courses");
  });

  it("getCourses throws on failure", async () => {
    fetchMock.mockResolvedValue(textResponse("", 500));
    await expect(getCourses()).rejects.toThrow("Failed to fetch courses");
  });

  it("getCourseBySlug requests the slug path", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ id: 1, slug: "go" }));
    await expect(getCourseBySlug("go")).resolves.toEqual({ id: 1, slug: "go" });
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/courses/go");
  });

  it("getCourseBySlug throws when not found", async () => {
    fetchMock.mockResolvedValue(textResponse("course not found", 404));
    await expect(getCourseBySlug("x")).rejects.toThrow("Course not found");
  });
});

describe("dashboard and registrations", () => {
  it("getDashboard returns data", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ Student: { Name: "Ann" } }));
    await expect(getDashboard()).resolves.toEqual({ Student: { Name: "Ann" } });
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/students/me/dashboard");
  });

  it("getDashboard throws a default message on failure", async () => {
    fetchMock.mockResolvedValue(textResponse("x", 500));
    await expect(getDashboard()).rejects.toThrow("Failed to get dashboard");
  });

  it("createRegistration posts ids and parses JSON", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ id: 9, status: "pending" }, 201));

    await expect(createRegistration(1, 2)).resolves.toEqual({
      id: 9,
      status: "pending",
    });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/v1/registrations");
    expect(JSON.parse(init.body)).toEqual({ student_id: 1, course_id: 2 });
  });

  it("createRegistration throws the raw server text on error", async () => {
    fetchMock.mockResolvedValue(
      textResponse("student is already registered for this course", 409)
    );
    await expect(createRegistration(1, 2)).rejects.toThrow(
      "student is already registered for this course"
    );
  });

  it("createRegistration returns raw text if the body is not JSON", async () => {
    fetchMock.mockResolvedValue(textResponse("created", 201));
    await expect(createRegistration(1, 2)).resolves.toBe("created");
  });

  it("getMyRegistrations hits the student's registrations endpoint", async () => {
    fetchMock.mockResolvedValue(jsonResponse([{ id: 1 }]));
    await expect(getMyRegistrations(7)).resolves.toEqual([{ id: 1 }]);
    expect(fetchMock.mock.calls[0][0]).toBe("/api/v1/students/7/registrations");
  });

  it("getMyRegistrations throws on failure", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ message: "bad" }, 500));
    await expect(getMyRegistrations(7)).rejects.toThrow("bad");
  });
});
