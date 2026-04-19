import { render, screen } from '@testing-library/react'
import TypeBadge from './TypeBadge'

describe('TypeBadge', () => {
  it('renders database type badge', () => {
    render(<TypeBadge type="database" />)
    expect(screen.getByText('database')).toBeInTheDocument()
  })

  it('renders all span types', () => {
    const types = ['internal', 'database', 'internal-service', 'middleware', 'external-service']
    for (const type of types) {
      const { unmount } = render(<TypeBadge type={type} />)
      expect(screen.getByText(type)).toBeInTheDocument()
      unmount()
    }
  })
})
