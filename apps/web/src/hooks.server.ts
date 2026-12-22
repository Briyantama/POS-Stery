import { redirect, type Handle } from "@sveltejs/kit";
import { guard } from "$lib/guard";
import { session as store } from "$lib/server/session";

/**
 * Server-edge role guard for the one POS web app (admin and cashier). The session lives in an
 * httpOnly cookie (see $lib/server/session).
 *
 * /api/*  — BFF proxy; manages its own auth (injects bearer, surfaces 401).
 * /auth/* — session endpoint; sets/clears the cookie itself.
 * /pos    — cashier area. Everything else except /login is the admin area ($lib/guard).
 */
export const handle: Handle = async ({ event, resolve }) => {
  const session = store.read(event.cookies);
  event.locals.session = session;

  const { pathname } = event.url;
  if (pathname.startsWith("/api") || pathname.startsWith("/auth")) {
    return resolve(event);
  }

  const to = guard(session?.role, pathname);
  if (to) throw redirect(303, to);
  return resolve(event);
};
