// cypress/support/commands.ts
Cypress.Commands.add('signUp', (email: string, password: string, name = 'Test User') => {
  cy.visit('/sign-up')
  cy.get('input[id="name"]').type(name)
  cy.get('input[id="email"]').type(email)
  cy.get('input[id="password"]').type(password)
  cy.get('button[type="submit"]').click()
})

Cypress.Commands.add('signIn', (email: string, password: string) => {
  cy.visit('/sign-in')
  cy.get('input[id="email"]').type(email)
  cy.get('input[id="password"]').type(password)
  cy.get('button[type="submit"]').click()
})

declare global {
  namespace Cypress {
    interface Chainable {
      signUp(email: string, password: string, name?: string): Chainable<void>
      signIn(email: string, password: string): Chainable<void>
    }
  }
}

export {}
