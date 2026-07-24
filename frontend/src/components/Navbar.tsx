import styles from './Navbar.module.css'

export function Navbar({
  sellerName,
  onLogout,
}: {
  sellerName?: string
  onLogout?: () => void
}) {
  const initials = sellerName
    ? sellerName
        .split(' ')
        .map((part) => part[0])
        .slice(0, 2)
        .join('')
        .toUpperCase()
    : ''

  return (
    <header className={styles.navbar}>
      <div className={styles.brand}>
        <span>Seller Dashboard</span>
      </div>
      {sellerName && (
        <div className={styles.actions}>
          <span
            className={styles.avatar}
            data-tooltip={sellerName}
            aria-label={sellerName}
            role="img"
          >
            {initials}
          </span>
          {onLogout && (
            <button type="button" className={styles.logoutButton} onClick={onLogout}>
              Salir
            </button>
          )}
        </div>
      )}
    </header>
  )
}
