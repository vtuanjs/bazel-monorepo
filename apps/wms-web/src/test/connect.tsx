import {
  createRouterTransport,
  type Transport,
  type ConnectRouter,
} from "@connectrpc/connect";
import { TransportProvider } from "@connectrpc/connect-query";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, type RenderOptions, type RenderResult } from "@testing-library/react";
import { App as AntdApp } from "antd";
import type { ReactElement, ReactNode } from "react";

/**
 * Test helpers for Connect-RPC components.
 * See https://connectrpc.com/docs/web/testing/.
 *
 * `createMockTransport` builds an in-memory transport from a router (no network,
 * no live backend). It serializes through the real schema, so it exercises the
 * full request/response path — preferred over mocking `fetch`.
 */
export function createMockTransport(
  routes: (router: ConnectRouter) => void,
): Transport {
  return createRouterTransport(routes);
}

/**
 * A fresh QueryClient per render, with retries off and caching disabled so RPC
 * failures surface immediately and tests don't bleed state into each other.
 */
function makeTestQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 0, staleTime: 0 },
      mutations: { retry: false },
    },
  });
}

export interface RenderWithProvidersOptions extends Omit<RenderOptions, "wrapper"> {
  transport: Transport;
  queryClient?: QueryClient;
}

/**
 * renderWithProviders mounts `ui` under the same provider stack connect-query
 * needs at runtime: TransportProvider (mock transport) → QueryClientProvider →
 * AntD `App` (so `App.useApp()` message/notification statics resolve).
 */
export function renderWithProviders(
  ui: ReactElement,
  { transport, queryClient, ...options }: RenderWithProvidersOptions,
): RenderResult {
  const client = queryClient ?? makeTestQueryClient();
  function Wrapper({ children }: { children: ReactNode }) {
    return (
      <TransportProvider transport={transport}>
        <QueryClientProvider client={client}>
          <AntdApp>{children}</AntdApp>
        </QueryClientProvider>
      </TransportProvider>
    );
  }
  return render(ui, { wrapper: Wrapper, ...options });
}
