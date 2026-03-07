// cypress/e2e/auth.cy.ts
function uniqueEmail() {
  return `user-${Date.now()}@test.com`
}

const PASSWORD = 'password123'

describe('Auth flows', () => {
  it('sign up redirects to /app with welcome prompt', () => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
    cy.contains('Welcome to Autobudget').should('be.visible')
  })

  it('sign in redirects to /app', () => {
    const email = uniqueEmail()
    cy.signUp(email, PASSWORD)
    cy.url().should('include', '/app')
    cy.request('POST', '/api/auth/sign-out')
    cy.signIn(email, PASSWORD)
    cy.url().should('include', '/app')
  })

  it('sign out redirects to /sign-in', () => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
    cy.contains('Sign out').click()
    cy.url().should('include', '/sign-in')
  })

  it('unauthenticated visit to /app redirects to /sign-in', () => {
    cy.clearCookies()
    cy.visit('/app')
    cy.url().should('include', '/sign-in')
  })

  it('authenticated visit to /sign-in redirects to /app', () => {
    cy.signUp(uniqueEmail(), PASSWORD)
    cy.url().should('include', '/app')
    cy.visit('/sign-in')
    cy.url().should('include', '/app')
  })
})
