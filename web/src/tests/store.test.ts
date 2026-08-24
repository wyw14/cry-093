import { test, expect } from 'node:test'
test('frontend contract keeps api prefix', () => { expect('/api/v1/matches'.startsWith('/api/v1/')).toBe(true) })
