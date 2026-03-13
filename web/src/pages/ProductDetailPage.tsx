import { useMutation, useQuery } from '@tanstack/react-query';
import { useNavigate, useParams } from 'react-router-dom';
import { api } from '../api/client';
import { useAuthStore } from '../store/auth';

export function ProductDetailPage() {
  const { productId = '' } = useParams();
  const navigate = useNavigate();
  const token = useAuthStore((state) => state.token);
  const { data: product } = useQuery({ queryKey: ['product', productId], queryFn: () => api.getProduct(productId) });
  const attemptMutation = useMutation({
    mutationFn: () => api.createAttempt(product?.seckill_item_id ?? ''),
    onSuccess: (data) => navigate(`/attempts/${data.attempt_id}`),
  });

	const stateLabel = (() => {
		if (!product?.session_starts_at || !product.session_ends_at) return '暂无活动';
		const now = Date.now();
		const start = new Date(product.session_starts_at).getTime();
		const end = new Date(product.session_ends_at).getTime();
		if (now < start) return '即将开始';
		if (now > end) return '活动已结束';
		return '抢购中';
	})();


  if (!product) {
    return <div className="panel">加载中...</div>;
  }

  return (
    <section className="detail-layout">
      <div className="detail-visual" style={{ backgroundImage: `url(${product.image_url})` }} />
      <div className="panel detail-panel">
        <p className="eyebrow">{stateLabel}</p>
        <h1>{product.name}</h1>
        <p>{product.description}</p>
        <div className="price-row big-price">
          <strong>¥{(product.seckill_price_cents ?? product.original_price_cents) / 100}</strong>
          <span>原价 ¥{product.original_price_cents / 100}</span>
        </div>
        <p className="hint">库存总量 {product.stock_total ?? 0}，单用户限购 1 件。</p>
        <div className="row-actions">
          <button
            className="primary"
            disabled={!product.seckill_item_id || stateLabel !== '抢购中' || attemptMutation.isPending}
            onClick={() => {
              if (!token) {
                navigate('/login');
                return;
              }
              attemptMutation.mutate();
            }}
          >
            立即秒杀
          </button>
          <button className="ghost" onClick={() => navigate('/products')}>
            返回列表
          </button>
        </div>
        {attemptMutation.error ? <p className="error">提交秒杀请求失败</p> : null}
      </div>
    </section>
  );
}
