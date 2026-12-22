import { describe, expect, it } from "vitest";
import { guard } from "./guard";

describe("guard", () => {
  it("keeps anonymous and unknown roles on /login", () => {
    expect(guard(undefined, "/dashboard")).toBe("/login");
    expect(guard("stock_manager", "/pos")).toBe("/login");
    expect(guard(undefined, "/login")).toBeNull();
  });
  it("sends each role home from / and /login", () => {
    expect(guard("admin", "/")).toBe("/dashboard");
    expect(guard("cashier", "/login")).toBe("/pos");
  });
  it("keeps cashiers out of admin pages and admins out of /pos", () => {
    expect(guard("cashier", "/products")).toBe("/pos");
    expect(guard("admin", "/pos")).toBe("/dashboard");
    expect(guard("admin", "/pos/receipt")).toBe("/dashboard");
  });
  it("lets a role into its own area, and does not treat /posters as /pos", () => {
    expect(guard("admin", "/inventory")).toBeNull();
    expect(guard("cashier", "/pos")).toBeNull();
    expect(guard("admin", "/posters")).toBeNull();
  });
});
