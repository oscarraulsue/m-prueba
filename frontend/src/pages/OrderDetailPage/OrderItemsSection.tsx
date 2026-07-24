import { EmptyState } from '../../components/StateViews'
import type { Order } from '../../types'
import { formatMoney } from '../../utils/formatMoney'
import styles from './OrderDetailPage.module.css'

export function OrderItemsSection({ order }: { order: Order }) {
  return (
    <section className={styles.panel}>
      <div className={`${styles.panelHeader} ${styles.compact}`}>
        <h2>Productos</h2>
      </div>
      {order.items.length === 0 ? (
        <EmptyState title="Sin productos" message="Esta orden no tiene productos." />
      ) : (
        <div className={styles.tableWrap}>
          <table aria-label="Productos de la orden">
            <thead>
              <tr>
                <th>Producto</th>
                <th>ID producto</th>
                <th className={styles.numericCell}>Cant.</th>
                <th className={styles.numericCell}>Precio unit.</th>
                <th className={styles.numericCell}>Total</th>
              </tr>
            </thead>
            <tbody>
              {order.items.map((item) => (
                <tr key={item.productId}>
                  <td data-label="Producto"><strong>{item.name}</strong></td>
                  <td data-label="ID producto">{item.productId}</td>
                  <td className={styles.numericCell} data-label="Cant.">{item.quantity}</td>
                  <td className={styles.numericCell} data-label="Precio unit.">{formatMoney(item.unitPriceCents)}</td>
                  <td className={styles.numericCell} data-label="Total">
                    {formatMoney(item.quantity * item.unitPriceCents)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
