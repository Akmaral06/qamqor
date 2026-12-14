import { describe, expect, it } from 'vitest'
import { homeFor } from './useAuth'

describe('homeFor', () => {
  it('routes a lawyer to the lawyer dashboard', () => {
    expect(homeFor('lawyer')).toBe('/lawyer')
  })

  it('routes an admin to the admin dashboard', () => {
    expect(homeFor('admin')).toBe('/admin')
  })

  it('routes a client (and any unrecognised role) to the client dashboard', () => {
    expect(homeFor('client')).toBe('/client')
    expect(homeFor('something-unexpected')).toBe('/client')
  })
})
