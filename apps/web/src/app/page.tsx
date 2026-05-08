import { Button } from '@vtuanjsorg/ui';
import type { Payment } from '@vtuanjsorg/api-client';

export default function HomePage() {
  return (
    <main>
      <h1>Welcome to vtuanjsorg</h1>
      <Button className="btn-primary">Get Started</Button>
    </main>
  );
}
