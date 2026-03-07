// cypress/e2e/dashboard.cy.ts
function uniqueEmail() {
  return `dash-${Date.now()}@test.com`
}

const PASSWORD = 'password123'

describe('Dashboard', () => {
  beforeEach(() => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
  })

  it('shows Set Up Payroll prompt when no payroll settings exist', () => {
    cy.visit('/app')
    cy.contains('Set Up Payroll').should('be.visible')
    cy.contains('Welcome to Autobudget').should('be.visible')
  })

  it('shows DD amount card after payroll and bills are configured', () => {
    // Set up payroll
    cy.visit('/app/settings')
    cy.get('[id="frequency"]').click()
    cy.contains('Bi-weekly').click()
    cy.get('input[name="nextPayDate"]').type('2026-04-01')
    cy.contains('Save Settings').click()

    // Add a bill
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Mortgage')
    cy.get('input[name="amount"]').type('2866.75')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    // Dashboard shows DD amount
    cy.visit('/app')
    cy.contains('Recommended direct deposit').should('be.visible')
    cy.get('[class*="font-mono"]').first().invoke('text').then(text => {
      const amount = parseFloat(text.replace(/[^0-9.]/g, ''))
      expect(amount).to.be.greaterThan(0)
    })
  })

  it('shows bill in Upcoming Bills when due in next pay period', () => {
    const today = new Date()
    const nextPayDate = new Date(today)
    nextPayDate.setDate(today.getDate() + 1)
    const nextPayStr = nextPayDate.toISOString().split('T')[0]

    cy.visit('/app/settings')
    cy.get('[id="frequency"]').click()
    cy.contains('Monthly').click()
    cy.get('input[name="nextPayDate"]').type(nextPayStr)
    cy.contains('Save Settings').click()

    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Rent')
    cy.get('input[name="amount"]').type('1500.00')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.visit('/app')
    cy.contains('Upcoming Bills').should('be.visible')
    cy.contains('Rent').should('be.visible')
  })
})
