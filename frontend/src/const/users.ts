export const DEMO_SELLERS = [
  { id: 'seller-001', name: 'Ana Alvarado' },
  { id: 'seller-002', name: 'Maria Lopez' },
  { id: 'seller-003', name: 'Agustin Ferrer' },
] as const

export type DemoSeller = (typeof DEMO_SELLERS)[number]
