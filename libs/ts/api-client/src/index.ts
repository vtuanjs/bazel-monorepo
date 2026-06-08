export interface Payment {
  id: string;
  amountCents: bigint;
  currency: string;
  status: string;
  createdAt: Date;
}
