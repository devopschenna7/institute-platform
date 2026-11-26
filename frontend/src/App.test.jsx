import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("./api/api", () => ({
  register: vi.fn(),
  login: vi.fn(),
  logout: vi.fn(),
  getMe: vi.fn(),
  getCourses: vi.fn(),
  getCourseBySlug: vi.fn(),
  getDashboard: vi.fn(),
  createRegistration: vi.fn(),
  getMyRegistrations: vi.fn(),
}));

import * as api from "./api/api";
import App from "./App";

function renderAt(path) {
  window.history.pushState({}, "", path);
  return render(<App />);
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe("Login page", () => {
  it("renders the form", () => {
    renderAt("/login");
    expect(screen.getByText("Welcome back")).toBeInTheDocument();
    expect(screen.getByPlaceholderText("you@example.com")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Login" })).toBeInTheDocument();
  });

  it("submits credentials and navigates to /courses on success", async () => {
    api.login.mockResolvedValue({ message: "login successful" });
    // /courses is protected; keep it pending so we only assert navigation.
    api.getMe.mockReturnValue(new Promise(() => {}));
    const user = userEvent.setup();
    renderAt("/login");

    await user.type(screen.getByPlaceholderText("you@example.com"), "a@b.c");
    await user.type(screen.getByPlaceholderText("Enter your password"), "pw");
    await user.click(screen.getByRole("button", { name: "Login" }));

    expect(api.login).toHaveBeenCalledWith("a@b.c", "pw");
    await waitFor(() => expect(window.location.pathname).toBe("/courses"));
  });

  it("shows the error message when login fails", async () => {
    api.login.mockRejectedValue(new Error("Login failed"));
    const user = userEvent.setup();
    renderAt("/login");

    await user.type(screen.getByPlaceholderText("you@example.com"), "a@b.c");
    await user.type(screen.getByPlaceholderText("Enter your password"), "bad");
    await user.click(screen.getByRole("button", { name: "Login" }));

    expect(await screen.findByText("Login failed")).toBeInTheDocument();
    expect(window.location.pathname).toBe("/login");
  });
});

describe("Register page", () => {
  it("shows the success card after registering", async () => {
    api.register.mockResolvedValue({ message: "account created successfully" });
    const user = userEvent.setup();
    renderAt("/register");

    const inputs = screen.getAllByRole("textbox");
    await user.type(inputs[0], "S100");
    await user.type(inputs[1], "a@b.c");
    await user.type(document.querySelector('input[type="password"]'), "pw");
    await user.click(screen.getByRole("button", { name: /create account|register|sign up/i }));

    await waitFor(() =>
      expect(api.register).toHaveBeenCalledWith("S100", "a@b.c", "pw")
    );
    expect(await screen.findByText("Account Created!")).toBeInTheDocument();
  });

  it("shows the error when registration fails", async () => {
    api.register.mockRejectedValue(new Error("Student already exists."));
    const user = userEvent.setup();
    renderAt("/register");

    const inputs = screen.getAllByRole("textbox");
    await user.type(inputs[0], "S100");
    await user.type(inputs[1], "a@b.c");
    await user.type(document.querySelector('input[type="password"]'), "pw");
    await user.click(screen.getByRole("button", { name: /create account|register|sign up/i }));

    expect(await screen.findByText("Student already exists.")).toBeInTheDocument();
    expect(screen.queryByText("Account Created!")).not.toBeInTheDocument();
  });
});

describe("ProtectedRoute", () => {
  it("shows a loader while checking the session", () => {
    api.getMe.mockReturnValue(new Promise(() => {}));
    renderAt("/my-registrations");
    expect(screen.getByText("Checking your account...")).toBeInTheDocument();
  });

  it("redirects unauthenticated users to /login", async () => {
    api.getMe.mockRejectedValue(new Error("Not authenticated"));
    const original = window.location;
    // jsdom does not implement navigation via location.href assignment.
    Object.defineProperty(window, "location", {
      configurable: true,
      value: { ...original, pathname: "/my-registrations", href: "/my-registrations" },
    });
    try {
      renderAt("/my-registrations");
      await waitFor(() => expect(window.location.href).toBe("/login"));
    } finally {
      Object.defineProperty(window, "location", {
        configurable: true,
        value: original,
      });
    }
  });
});

describe("Courses page", () => {
  it("lists courses for an authenticated student", async () => {
    api.getMe.mockResolvedValue({ student_id: 1 });
    api.getCourses.mockResolvedValue([
      { id: 1, name: "Go Basics", slug: "go-basics", description: "Learn Go", duration: "4 weeks", level: "beginner" },
    ]);
    api.getDashboard.mockResolvedValue({ Student: { Name: "Ann" }, Registrations: [] });

    renderAt("/courses");

    expect(await screen.findByText("Go Basics")).toBeInTheDocument();
    expect(screen.getByText(/Welcome,/)).toHaveTextContent("Ann");
  });
});
