// cypress/e2e/bills.cy.ts
function uniqueEmail() {
  return `bills-${Date.now()}@test.com`
}

const PASSWORD = 'password123'

describe('Bills CRUD', () => {
  beforeEach(() => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
  })

  it('adds a monthly bill and sees it in the table as Active', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Internet')
    cy.get('input[name="amount"]').type('89.99')
    cy.get('input[name="dueDay"]').type('15')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.url().should('include', '/app/bills')
    cy.contains('Internet').should('be.visible')
    cy.contains('Active').should('be.visible')
    cy.contains('$89.99').should('be.visible')
  })

  it('edits a bill name and sees the update in the table', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Old Name')
    cy.get('input[name="amount"]').type('50.00')
    cy.get('input[name="dueDay"]').type('1')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.contains('tr', 'Old Name').find('a[href*="/edit"]').click()
    cy.get('input[name="name"]').clear().type('New Name')
    cy.contains('Save Changes').click()

    cy.url().should('include', '/app/bills')
    cy.contains('New Name').should('be.visible')
    cy.contains('Old Name').should('not.exist')
  })

  it('pauses a bill and sees the Paused badge', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('Netflix')
    cy.get('input[name="amount"]').type('22.99')
    cy.get('input[name="dueDay"]').type('5')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.contains('tr', 'Netflix').find('a[href*="/edit"]').click()
    cy.contains('Pause Bill').click()

    cy.url().should('include', '/app/bills')
    cy.contains('tr', 'Netflix').contains('Paused').should('be.visible')
  })

  it('deletes a bill and confirms it is removed from the table', () => {
    cy.visit('/app/bills/new')
    cy.get('input[name="name"]').type('ToDelete')
    cy.get('input[name="amount"]').type('10.00')
    cy.get('input[name="dueDay"]').type('10')
    cy.get('input[name="startDate"]').type('2026-01-01')
    cy.contains('Add Bill').click()

    cy.contains('tr', 'ToDelete').find('a[href*="/edit"]').click()
    cy.contains('Delete').click()

    cy.url().should('include', '/app/bills')
    cy.contains('ToDelete').should('not.exist')
  })
})
