import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';

export function ProductsPage() {
  const navigate = useNavigate();
  const { data, isLoading } = useQuery({ queryKey: ['products'], queryFn: api.listProducts });

  return (
    <section className="stack">
      <div className="section-heading">
        <div>
          <p className="eyebrow">Activity Floor</p>
          <h1>秒杀商品</h1>
        </div>
        <p className="hint">同步响应只负责受理请求，真实下单在 Kafka 消费侧完成。</p>
      </div>
      <div className="product-grid">
        {isLoading ? <div className="panel">加载中...</div> : null}
        {data?.map((product) => (
          <article key={product.id} className="product-card" onClick={() => navigate(`/products/${product.id}`)}>
            <div className="product-visual" style={{ backgroundImage: `url(${product.image_url})` }} />
            <div className="product-body">
              <h2>{product.name}</h2>
              <p>{product.description}</p>
              <div className="price-row">
                <strong>¥{(product.seckill_price_cents ?? product.original_price_cents) / 100}</strong>
                <span>原价 ¥{product.original_price_cents / 100}</span>
              </div>
              <span className="pill">库存 {product.stock_total ?? 0}</span>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

