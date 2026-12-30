import { Turnstile as TurnstileWidget, type TurnstileInstance } from '@marsidev/react-turnstile';
import { useCallback, useMemo, useRef, useState } from 'react';

const SITE_KEY = import.meta.env.VITE_TURNSTILE_SITE_KEY || '1x00000000000000000000AA';
const TOKEN_TIMEOUT_MS = 30_000;

/**
 * Cloudflare Turnstile bot protection. Every token the backend verifies can only be used once, so `getToken`
 * resets the widget and asks it for a fresh token for every request (also for the second step of a login).
 * Calls wait for the widget to load and for each other, as one widget can only work on one token at a time.
 */
export function useTurnstile() {
  const ref = useRef<TurnstileInstance>(null);

  const queue = useRef<Promise<unknown>>(Promise.resolve());
  const [loaded] = useState(() => {
    let resolve = () => {};
    const promise = new Promise<void>((done) => {
      resolve = done;
    });
    return { promise, resolve };
  });

  const requestToken = useCallback(async () => {
    await Promise.race([loaded.promise, new Promise((done) => setTimeout(done, TOKEN_TIMEOUT_MS))]);

    const widget = ref.current;
    if (!widget) throw new Error('De beveiligingscontrole is nog niet geladen. Probeer het opnieuw.');

    widget.reset();
    widget.execute();

    try {
      return await widget.getResponsePromise(TOKEN_TIMEOUT_MS);
    } catch {
      throw new Error('De beveiligingscontrole is mislukt. Ververs de pagina en probeer het opnieuw.');
    }
  }, [loaded]);

  const getToken = useCallback(() => {
    const token = queue.current.then(requestToken);
    queue.current = token.catch(() => undefined);
    return token;
  }, [requestToken]);

  const widget = useMemo(
    () => (
      <TurnstileWidget
        ref={ref}
        siteKey={SITE_KEY}
        onWidgetLoad={loaded.resolve}
        options={{ execution: 'execute', appearance: 'interaction-only', language: 'nl', size: 'flexible' }}
      />
    ),
    [loaded],
  );

  return { getToken, widget } as const;
}
