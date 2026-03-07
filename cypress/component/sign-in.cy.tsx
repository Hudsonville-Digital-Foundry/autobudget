// cypress/component/sign-in.cy.tsx
import React from 'react'
import SignInPage from '../../src/app/(auth)/sign-in/page'
import { AppRouterContext } from 'next/dist/shared/lib/app-router-context.shared-runtime'

const baseRouter = {
  back: () => {},
  forward: () => {},
  push: () => {},
  replace: () => {},
  refresh: () => {},
  prefetch: () => {},
}

function mountWithRouter(routerOverrides: Record<string, unknown> = {}) {
  cy.mount(
    <AppRouterContext.Provider value={{ ...baseRouter, ...routerOverrides } as any}>
      <SignInPage />
    </AppRouterContext.Provider>
  )
}

describe('SignInPage', () => {
  it('renders email, password fields and submit button', () => {
    mountWithRouter()
    cy.get('input[type="email"]').should('exist')
    cy.get('input[type="password"]').should('exist')
    cy.contains('button[type="submit"]', 'Sign in').should('exist')
  })

  it('calls sign-in endpoint with credentials on submit', () => {
    cy.intercept('POST', '/api/auth/sign-in/email', {
      statusCode: 200,
      body: { token: 'fake-token', user: { id: '1', email: 'test@example.com' } },
    }).as('signInRequest')

    const pushStub = cy.stub().as('routerPush')
    mountWithRouter({ push: pushStub })

    cy.get('input[type="email"]').type('test@example.com')
    cy.get('input[type="password"]').type('secret123')
    cy.contains('button[type="submit"]', 'Sign in').click()

    cy.wait('@signInRequest').its('request.body').should('deep.include', {
      email: 'test@example.com',
      password: 'secret123',
    })
  })

  it('shows error message when sign-in fails', () => {
    cy.intercept('POST', '/api/auth/sign-in/email', {
      statusCode: 401,
      body: { message: 'Invalid email or password', code: 'INVALID_EMAIL_OR_PASSWORD' },
    }).as('signInFail')

    mountWithRouter()

    cy.get('input[type="email"]').type('bad@example.com')
    cy.get('input[type="password"]').type('wrongpassword')
    cy.contains('button[type="submit"]', 'Sign in').click()

    cy.wait('@signInFail')
    cy.get('.text-destructive').should('be.visible')
  })
})
