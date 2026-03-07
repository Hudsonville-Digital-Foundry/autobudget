// cypress/component/sign-up.cy.tsx
import React from 'react'
import SignUpPage from '../../src/app/(auth)/sign-up/page'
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
      <SignUpPage />
    </AppRouterContext.Provider>
  )
}

describe('SignUpPage', () => {
  it('renders name, email, password fields and submit button', () => {
    mountWithRouter()
    cy.get('#name').should('exist')
    cy.get('input[type="email"]').should('exist')
    cy.get('input[type="password"]').should('exist')
    cy.contains('button[type="submit"]', 'Create account').should('exist')
  })

  it('calls sign-up endpoint with credentials on submit', () => {
    cy.intercept('POST', '/api/auth/sign-up/email', {
      statusCode: 200,
      body: { token: 'fake-token', user: { id: '1', email: 'test@example.com', name: 'Test User' } },
    }).as('signUpRequest')

    const pushStub = cy.stub().as('routerPush')
    mountWithRouter({ push: pushStub })

    cy.get('#name').type('Test User')
    cy.get('input[type="email"]').type('test@example.com')
    cy.get('input[type="password"]').type('secret123')
    cy.contains('button[type="submit"]', 'Create account').click()

    cy.wait('@signUpRequest').its('request.body').should('deep.include', {
      email: 'test@example.com',
      password: 'secret123',
      name: 'Test User',
    })
  })

  it('shows error message when sign-up fails', () => {
    cy.intercept('POST', '/api/auth/sign-up/email', {
      statusCode: 422,
      body: { message: 'Email already in use', code: 'USER_ALREADY_EXISTS' },
    }).as('signUpFail')

    mountWithRouter()

    cy.get('#name').type('Test User')
    cy.get('input[type="email"]').type('existing@example.com')
    cy.get('input[type="password"]').type('secret123')
    cy.contains('button[type="submit"]', 'Create account').click()

    cy.wait('@signUpFail')
    cy.get('.text-destructive').should('be.visible')
  })
})
