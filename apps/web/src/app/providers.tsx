'use client';

import { createConnectTransport } from '@connectrpc/connect-web';
import { TransportProvider } from '@connectrpc/connect-query';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState } from 'react';

// Point at the iam-service Connect endpoint. Override per environment via
// NEXT_PUBLIC_API_BASE_URL (replaced at container start by docker-entrypoint.sh).
const baseUrl = process.env.NEXT_PUBLIC_API_BASE_URL ?? 'http://localhost:8080';

export function Providers({ children }: { children: React.ReactNode }) {
  // One transport + one QueryClient per browser session.
  const [transport] = useState(() => createConnectTransport({ baseUrl }));
  const [queryClient] = useState(() => new QueryClient());

  return (
    <TransportProvider transport={transport}>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </TransportProvider>
  );
}
