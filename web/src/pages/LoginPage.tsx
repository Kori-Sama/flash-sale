import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import { useAuthStore } from '../store/auth';

export function LoginPage() {
  const navigate = useNavigate();
  const setSession = useAuthStore((state) => state.setSession);
  const [phone, setPhone] = useState('13800138000');
  const [code, setCode] = useState('123456');
  const [debugCode, setDebugCode] = useState<string | null>(null);

  const smsMutation = useMutation({
    mutationFn: () => api.sendSms(phone),
    onSuccess: (data) => setDebugCode(data.code),
  });

  const loginMutation = useMutation({
    mutationFn: () => api.login(phone, code),
    onSuccess: (data) => {
      setSession(data.token, data.user);
      navigate('/products');
    },
  });

  return (
    <section className="hero-grid">
      <div className="hero-card accent-card">
        <p className="eyebrow">High Concurrency Demo</p>
        <h1>面向秒杀场景的分布式演示系统</h1>
        <p>
          前端只连网关，后端经过 Redis 预扣库存、Kafka 异步下单和模拟支付闭环。这里的验证码是调试模式，便于直接验证主链路。
        </p>
      </div>
      <div className="hero-card panel">
        <h2>登录</h2>
        <label>
          手机号
          <input value={phone} onChange={(event) => setPhone(event.target.value)} />
        </label>
        <label>
          验证码
          <input value={code} onChange={(event) => setCode(event.target.value)} />
        </label>
        <div className="row-actions">
          <button className="primary" onClick={() => smsMutation.mutate()} disabled={smsMutation.isPending}>
            发送验证码
          </button>
          <button className="ghost" onClick={() => loginMutation.mutate()} disabled={loginMutation.isPending}>
            登录
          </button>
        </div>
        {debugCode ? <p className="hint">调试验证码: {debugCode}</p> : <p className="hint">默认模拟验证码为 123456</p>}
        {smsMutation.error ? <p className="error">发送失败</p> : null}
        {loginMutation.error ? <p className="error">登录失败，请检查验证码</p> : null}
      </div>
    </section>
  );
}

