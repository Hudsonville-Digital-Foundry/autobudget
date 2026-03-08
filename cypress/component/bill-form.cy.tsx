// cypress/component/bill-form.cy.tsx
import React from 'react'
import { BillForm } from '../../src/components/bill-form'
// Provide a minimal AppRouterContext so useRouter() doesn't throw
// "invariant expected app router to be mounted" in component tests.
import { AppRouterContext, type AppRouterInstance } from 'next/dist/shared/lib/app-router-context.shared-runtime'

const mockRouter: AppRouterInstance = {
  back: () => {},
  forward: () => {},
  push: () => {},
  replace: () => {},
  refresh: () => {},
  prefetch: () => {},
}

function mountWithRouter(component: React.ReactNode) {
  cy.mount(
    <AppRouterContext.Provider value={mockRouter}>
      {component}
    </AppRouterContext.Provider>
  )
}

describe('BillForm', () => {
  it('renders all required fields', () => {
    const onSubmit = cy.stub().as('onSubmit').resolves()
    mountWithRouter(
      <BillForm
        onSubmit={async (data) => { onSubmit(data) }}
        submitLabel="Add Bill"
      />
    )
    cy.get('input[name="name"]').should('exist')
    cy.get('input[name="amount"]').should('exist')
    cy.get('input[name="dueDay"]').should('exist')
    cy.get('input[name="startDate"]').should('exist')
    cy.contains('button[type="submit"]', 'Add Bill').should('exist')
  })

  it('hides due months picker for monthly frequency (default)', () => {
    mountWithRouter(
      <BillForm
        onSubmit={async () => {}}
        submitLabel="Save"
      />
    )
    // Default frequency is monthly — due months section should not be present
    cy.contains('Due Months').should('not.exist')
  })

  it('shows due months picker when frequency is quarterly', () => {
    mountWithRouter(
      <BillForm
        onSubmit={async () => {}}
        submitLabel="Save"
      />
    )
    // Open the shadcn Select trigger (has id="frequency")
    cy.get('[id="frequency"]').click()
    // Click the Quarterly option inside the dropdown portal
    cy.contains('[role="option"]', 'Quarterly').click()
    // Due months section should now appear
    cy.contains('Due Months').should('exist')
    // Spot-check a few month buttons (rendered as 3-letter abbreviations)
    cy.contains('button', 'Jan').should('exist')
    cy.contains('button', 'Jun').should('exist')
    cy.contains('button', 'Dec').should('exist')
  })

  it('hides due months picker when switching back to monthly', () => {
    mountWithRouter(
      <BillForm
        onSubmit={async () => {}}
        submitLabel="Save"
      />
    )
    // Switch to quarterly
    cy.get('[id="frequency"]').click()
    cy.contains('[role="option"]', 'Quarterly').click()
    cy.contains('Due Months').should('exist')

    // Switch back to monthly
    cy.get('[id="frequency"]').click()
    cy.contains('[role="option"]', 'Monthly').click()
    cy.contains('Due Months').should('not.exist')
  })

  it('toggles month button selection', () => {
    mountWithRouter(
      <BillForm
        onSubmit={async () => {}}
        submitLabel="Save"
      />
    )
    // Switch to quarterly to show the month picker
    cy.get('[id="frequency"]').click()
    cy.contains('[role="option"]', 'Quarterly').click()

    // Click January — should become selected (gets bg-primary class)
    cy.contains('button', 'Jan').click()
    cy.contains('button', 'Jan').should('have.class', 'bg-primary')

    // Click January again — should be deselected
    cy.contains('button', 'Jan').click()
    cy.contains('button', 'Jan').should('not.have.class', 'bg-primary')
  })

  it('calls onSubmit with correct shape on valid submit', () => {
    const onSubmit = cy.stub().as('onSubmit').resolves()

    // Use a router mock where push is a stub so we can verify navigation
    // doesn't blow up (the component calls router.push after onSubmit resolves)
    const pushSpy = cy.stub().as('routerPush')
    const routerWithSpy: AppRouterInstance = { ...mockRouter, push: pushSpy }

    cy.mount(
      <AppRouterContext.Provider value={routerWithSpy}>
        <BillForm
          onSubmit={async (data) => { onSubmit(data) }}
          submitLabel="Add Bill"
        />
      </AppRouterContext.Provider>
    )

    cy.get('input[name="name"]').type('Electric Bill')
    cy.get('input[name="amount"]').type('120.50')
    cy.get('input[name="dueDay"]').type('15')
    cy.get('input[name="startDate"]').type('2026-01-01')

    // Submit the form
    cy.contains('button[type="submit"]', 'Add Bill').click()

    cy.get('@onSubmit').should('have.been.calledOnce')
    cy.get('@onSubmit').should('have.been.calledWithMatch', {
      name: 'Electric Bill',
      amount: '120.50',
      dueDay: 15,
      startDate: '2026-01-01',
      frequency: 'monthly',
      dueMonths: null,
    })
  })
})
