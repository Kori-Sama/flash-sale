import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { Payment } from '../api/types';
import { useAuthStore } from '../store/auth';

export function OrdersPage() {
  const navigate = useNavigate();
  const token = useAuthStore((state) => state.token);
  const queryClient = useQueryClient();
  const [payment, setPayment] = useState<Payment | null>(null);

  const ordersQuery = useQuery({
    queryKey: ['orders'],
    queryFn: api.listOrders,
    enabled: Boolean(token),
    refetchInterval: 3000,
  });

  const createPayment = useMutation({
    mutationFn: api.createPayment,
    onSuccess: (data) => setPayment(data),
  });

  const successMutation = useMutation({
    mutationFn: api.mockPaymentSuccess,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['orders'] });
    },
  });

  const failMutation = useMutation({
    mutationFn: api.mockPaymentFail,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['orders'] });
    },
  });

  if (!token) {
    return (
      <section className="panel">
        <h1>请先登录</h1>
        <button className="primary" onClick={() => navigate('/login')}>
          去登录
        </button>
      </section>
    );
  }

  return (
    <section className="stack">
      <div className="section-heading">
        <div>
          <p className="eyebrow">Orders</p>
          <h1>订单中心</h1>
        </div>
      </div>
      {payment ? (
        <div className="panel payment-panel">
          <h2>模拟支付面板</h2>
          <p>支付单 {payment.id}</p>
          <div className="row-actions">
            <button className="primary" onClick={() => successMutation.mutate(payment.id)}>
              模拟支付成功
            </button>
            <button className="ghost" onClick={() => failMutation.mutate(payment.id)}>
              模拟支付失败
            </button>
          </div>
        </div>
      ) : null}
      <div className="order-list">
        {ordersQuery.data?.map((order) => (
          <article key={order.id} className="panel order-card">
            <div>
              <p className="eyebrow">{order.status}</p>
              <h2>订单 {order.id.slice(0, 8)}</h2>
              <p>金额 ¥{order.amount_cents / 100}</p>
              <p className="hint">支付截止 {new Date(order.payment_deadline).toLocaleString()}</p>
            </div>
            {order.status === 'PENDING_PAYMENT' ? (
              <button className="primary" onClick={() => createPayment.mutate(order.id)}>
                创建支付单
              </button>
            ) : null}
          </article>
        ))}
      </div>
    </section>
  );
}

