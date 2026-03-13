export type User = {
  id: string;
  phone: string;
  created_at: string;
};

export type LoginResponse = {
  token: string;
  user: User;
};

export type SmsResponse = {
  phone: string;
  code: string;
  expires_in_seconds: number;
};

export type Product = {
  id: string;
  name: string;
  description: string;
  image_url: string;
  original_price_cents: number;
  seckill_item_id?: string;
  seckill_price_cents?: number;
  stock_total?: number;
  session_starts_at?: string;
  session_ends_at?: string;
};

export type AttemptResponse = {
  attempt_id: string;
  status: string;
  reason?: string;
};

export type Attempt = {
  attempt_id: string;
  status: string;
  reason?: string;
  user_id?: string;
  product_id?: string;
  seckill_item_id?: string;
  order_id?: string;
  amount_cents?: number;
  updated_at?: string;
};

export type Order = {
  id: string;
  attempt_id: string;
  user_id: string;
  product_id: string;
  seckill_item_id: string;
  quantity: number;
  amount_cents: number;
  status: string;
  payment_deadline: string;
  created_at: string;
  updated_at: string;
};

export type Payment = {
  id: string;
  order_id: string;
  user_id: string;
  amount_cents: number;
  status: string;
  expires_at: string;
  created_at: string;
  updated_at: string;
};

