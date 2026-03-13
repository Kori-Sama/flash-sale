import axios from 'axios';
import type { Attempt, AttemptResponse, LoginResponse, Order, Payment, Product, SmsResponse } from './types';
import { useAuthStore } from '../store/auth';

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? '',
});

client.interceptors.request.use((config) => {
  const token = useAuthStore.getState().token;
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const api = {
  async sendSms(phone: string) {
    const { data } = await client.post<SmsResponse>('/api/v1/auth/sms/send', { phone });
    return data;
  },
  async login(phone: string, code: string) {
    const { data } = await client.post<LoginResponse>('/api/v1/auth/login', { phone, code });
    return data;
  },
  async listProducts() {
    const { data } = await client.get<Product[]>('/api/v1/products');
    return data;
  },
  async getProduct(productId: string) {
    const { data } = await client.get<Product>(`/api/v1/products/${productId}`);
    return data;
  },
  async createAttempt(seckillItemID: string) {
    const { data } = await client.post<AttemptResponse>('/api/v1/seckill/attempts', { seckill_item_id: seckillItemID });
    return data;
  },
  async getAttempt(attemptId: string) {
    const { data } = await client.get<Attempt>(`/api/v1/seckill/attempts/${attemptId}`);
    return data;
  },
  async listOrders() {
    const { data } = await client.get<Order[]>('/api/v1/orders');
    return data;
  },
  async createPayment(orderId: string) {
    const { data } = await client.post<Payment>('/api/v1/payments', { order_id: orderId });
    return data;
  },
  async mockPaymentSuccess(paymentId: string) {
    const { data } = await client.post<Payment>(`/api/v1/payments/${paymentId}/mock-success`);
    return data;
  },
  async mockPaymentFail(paymentId: string) {
    const { data } = await client.post<Payment>(`/api/v1/payments/${paymentId}/mock-fail`);
    return data;
  },
};
