'use client';

import { Button } from '@vtuanjsorg/ui';
import { HealthQuery } from '@vtuanjsorg/api-client';
import { useQuery } from '@connectrpc/connect-query';

export default function HomePage() {
  // connect-query: pass the generated method descriptor straight to useQuery.
  const { data, isLoading, error } = useQuery(HealthQuery.check, {});

  return (
    <main>
      <h1>Welcome to vtuanjsorg</h1>
      <Button className="btn-primary">Get Started</Button>
      <pre>
        {isLoading
          ? 'Checking health…'
          : error
            ? `Error: ${error.message}`
            : JSON.stringify(data, null, 2)}
      </pre>
    </main>
  );
}
