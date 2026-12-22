// Where each role lives. A signed-in user outside their area is sent home, never shown a 403 page.
const HOME: Record<string, string> = { admin: "/dashboard", cashier: "/pos" };

/** The redirect target for this role and path, or null when the request may proceed. */
export function guard(role: string | undefined, pathname: string): string | null {
  const home = role ? HOME[role] : undefined;
  if (!home) return pathname === "/login" ? null : "/login";
  const needed = pathname === "/pos" || pathname.startsWith("/pos/") ? "cashier" : "admin";
  return pathname === "/" || pathname === "/login" || role !== needed ? home : null;
}
