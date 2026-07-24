import { useState, type FormEvent } from 'react'

import { DEMO_SELLERS } from '../../const/users'
import { useSession } from '../../context/SessionContext'
import ui from '../../styles/ui.module.css'
import styles from './LoginPage.module.css'

export default function LoginPage() {
  const { login } = useSession()
  const [sellerId, setSellerId] = useState('')
  const [error, setError] = useState('')

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!sellerId) {
      setError('Selecciona un vendedor demo para ingresar.')
      return
    }
    const ok = login(sellerId)
    if (!ok) {
      setError('Vendedor demo no válido.')
    }
  }

  return (
    <div className={styles.wrapper}>
      <span className={styles.eyebrow}>Demo session</span>
      <h1 className={styles.title}>Ingresar al dashboard</h1>
      <p className={styles.subtitle}>
        Selecciona el seller demo para administrar órdenes y preguntas de compradores.
      </p>
      {error && <p className={styles.error}>{error}</p>}
      <form onSubmit={handleSubmit}>
        <label className={styles.field}>
          Seller ID
          <select
            value={sellerId}
            onChange={(event) => setSellerId(event.target.value)}
            autoFocus
          >
            <option value="">Selecciona un vendedor</option>
            {DEMO_SELLERS.map((seller) => (
              <option key={seller.id} value={seller.id}>
                {seller.id} · {seller.name}
              </option>
            ))}
          </select>
        </label>
        <button type="submit" className={ui.primaryButton} style={{ width: '100%' }}>
          Ingresar
        </button>
      </form>
    </div>
  )
}
