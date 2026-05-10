import { Button } from '@vtuanjsorg/ui';
import type { Payment } from '@vtuanjsorg/api-client';

const mockPayment: Payment = {
  id: 'pay_123',
  amountCents: BigInt(1000),
  currency: 'USD',
  status: 'completed',
  createdAt: new Date(),
};

export default function HomePage() {
  return (
    <main>
      <h1>Welcome to vtuanjsorg</h1>
      <Button className="btn-primary">Get Started</Button>
      <pre>
        {JSON.stringify(
          { ...mockPayment, amountCents: mockPayment.amountCents.toString() },
          null,
          2,
        )}
      </pre>
    </main>
  );
}
