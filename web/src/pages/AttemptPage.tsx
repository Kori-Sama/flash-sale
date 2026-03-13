import { useQuery } from '@tanstack/react-query';
import { Link, useParams } from 'react-router-dom';
import { api } from '../api/client';

const terminalStatuses = new Set(['REJECTED', 'ORDER_CREATED', 'PAID', 'CANCELLED']);

export function AttemptPage() {
  const { attemptId = '' } = useParams();
  const { data, isLoading } = useQuery({
    queryKey: ['attempt', attemptId],
    queryFn: () => api.getAttempt(attemptId),
    refetchInterval: (query) => {
      const status = query.state.data?.status;
      return status && terminalStatuses.has(status) ? false : 1500;
    },
  });

  return (
    <section className="panel attempt-panel">
      <p className="eyebrow">Queue Tracker</p>
      <h1>抢购排队状态</h1>
      {isLoading ? <p>查询中...</p> : null}
      {data ? (
        <>
          <div className="attempt-status">{data.status}</div>
          {data.reason ? <p className="error">原因: {data.reason}</p> : null}
          {data.order_id ? (
            <p>
              已生成订单，前往 <Link to="/orders">订单中心</Link> 完成支付。
            </p>
          ) : null}
          {data.status === 'PAID' ? <p>支付成功，订单已完成。</p> : null}
          {data.status === 'QUEUED' ? <p className="hint">请求已受理，系统正在异步创建订单。</p> : null}
        </>
      ) : null}
    </section>
  );
}

