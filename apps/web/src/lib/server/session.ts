import { dev } from '$app/environment';
import { createSessionStore } from '@stery/kit/sveltekit/session';

/** Server-only session of the one POS web app (admin and cashier): the token lives in an HttpOnly cookie. */
export const session = createSessionStore({ cookie: 'pos_session', secure: !dev });

/** Store an admin is working in; sent upstream as X-Store-ID. Set by the store selector. Cashiers are bound to their login store. */
export const STORE_COOKIE = 'pos_admin_store';
