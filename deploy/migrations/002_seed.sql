INSERT INTO products (id, name, description, image_url, original_price_cents)
VALUES
  ('7f7746a8-ec31-4da6-a245-1706f9b09f01', 'Turbo Headset', '低延迟无线耳机，适合直播和抢购场景。', 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?auto=format&fit=crop&w=1200&q=80', 59900),
  ('7f7746a8-ec31-4da6-a245-1706f9b09f02', 'Edge Keyboard', '紧凑型机械键盘，适合高频录入。', 'https://images.unsplash.com/photo-1511467687858-23d96c32e4ae?auto=format&fit=crop&w=1200&q=80', 89900)
ON CONFLICT (id) DO NOTHING;

INSERT INTO seckill_sessions (id, name, starts_at, ends_at)
VALUES
  ('59b5dcb5-0ec5-49d5-98f8-fd7dd3f9e001', 'Demo Flash Sale', NOW() - INTERVAL '10 minutes', NOW() + INTERVAL '7 days'),
  ('59b5dcb5-0ec5-49d5-98f8-fd7dd3f9e002', 'Next Window', NOW() + INTERVAL '1 day', NOW() + INTERVAL '2 days')
ON CONFLICT (id) DO NOTHING;

INSERT INTO seckill_items (id, session_id, product_id, price_cents, stock_total, limit_per_user)
VALUES
  ('7aef1bc0-b996-47ed-98ab-cded4af4c001', '59b5dcb5-0ec5-49d5-98f8-fd7dd3f9e001', '7f7746a8-ec31-4da6-a245-1706f9b09f01', 19900, 100, 1),
  ('7aef1bc0-b996-47ed-98ab-cded4af4c002', '59b5dcb5-0ec5-49d5-98f8-fd7dd3f9e002', '7f7746a8-ec31-4da6-a245-1706f9b09f02', 29900, 50, 1)
ON CONFLICT (id) DO NOTHING;

