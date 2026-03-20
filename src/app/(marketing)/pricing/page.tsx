import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { Check, ArrowRight } from 'lucide-react'

const freeFeatures = [
  'Direct deposit calculator',
  'Bill tracking & management',
  '12-month escrow projection',
  'Pay schedule configuration',
  'Dark mode',
]

const premiumFeatures = [
  'Everything in Free',
  'Savings goals with auto-contributions',
  'Household sharing',
  'Bank syncing',
  'Priority support',
  'Advanced projections',
]

const comparisonRows = [
  { feature: 'Direct deposit calculator', free: true, premium: true },
  { feature: 'Bill tracking & management', free: true, premium: true },
  { feature: '12-month escrow projection', free: true, premium: true },
  { feature: 'Pay schedule configuration', free: true, premium: true },
  { feature: 'Dark mode', free: true, premium: true },
  { feature: 'Savings goals with auto-contributions', free: false, premium: true },
  { feature: 'Household sharing', free: false, premium: true },
  { feature: 'Bank syncing', free: false, premium: true },
  { feature: 'Priority support', free: false, premium: true },
  { feature: 'Advanced projections', free: false, premium: true },
]

const faqs = [
  {
    question: 'Is there a free trial?',
    answer: 'The core app is free forever. Premium features will have a trial when they launch.',
  },
  {
    question: 'Can I cancel anytime?',
    answer: 'Yes. Premium is month-to-month with no contracts.',
  },
  {
    question: 'Do I need to connect my bank?',
    answer: 'No — Autobudget works without bank connections. Bank syncing is coming soon as an optional premium feature.',
  },
  {
    question: 'What payment methods do you accept?',
    answer: "We'll accept major credit cards when Premium launches.",
  },
  {
    question: 'Is my data secure?',
    answer: 'Yes. All data is encrypted in transit and at rest.',
  },
]

export const metadata = {
  title: 'Pricing — Autobudget',
  description: 'Start budgeting for free. Premium features coming soon.',
}

export default function PricingPage() {
  return (
    <>
      {/* ── Header ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-6">
          <h1 className="text-4xl sm:text-6xl font-bold tracking-tighter">
            Simple pricing
          </h1>
          <p className="text-lg text-muted-foreground max-w-md">
            Start free. Upgrade when you&apos;re ready.
          </p>
        </div>
      </section>

      {/* ── Pricing Cards ── */}
      <section className="bg-card py-24">
        <div className="max-w-6xl mx-auto px-6">
          <div className="grid sm:grid-cols-2 gap-6 max-w-4xl mx-auto">
            {/* Free Tier */}
            <div className="bg-card rounded-sm p-8 flex flex-col gap-6 border border-border">
              <div className="flex flex-col gap-2">
                <p className="text-sm font-medium uppercase tracking-widest text-muted-foreground">
                  Free
                </p>
                <div className="flex items-baseline gap-1">
                  <span className="text-5xl font-bold tracking-tighter">$0</span>
                  <span className="text-muted-foreground">/forever</span>
                </div>
                <p className="text-muted-foreground">
                  Everything you need to automate your budget
                </p>
              </div>

              <ul className="flex flex-col gap-3 flex-1">
                {freeFeatures.map((feature) => (
                  <li key={feature} className="flex items-center gap-3">
                    <Check className="size-4 text-primary shrink-0" />
                    <span className="text-sm">{feature}</span>
                  </li>
                ))}
              </ul>

              <Button size="lg" className="w-full" asChild>
                <Link href="/sign-up">
                  Get started free <ArrowRight className="size-4 ml-2" />
                </Link>
              </Button>
            </div>

            {/* Premium Tier */}
            <div className="bg-accent rounded-sm p-8 flex flex-col gap-6">
              <div className="flex flex-col gap-2">
                <span className="bg-primary/10 text-primary text-xs uppercase tracking-widest px-3 py-1 rounded-sm inline-block self-start">
                  Coming Soon
                </span>
                <p className="text-sm font-medium uppercase tracking-widest text-muted-foreground mt-1">
                  Premium
                </p>
                <div className="flex items-baseline gap-1">
                  <span className="text-5xl font-bold tracking-tighter">$5</span>
                  <span className="text-muted-foreground">/month</span>
                </div>
                <p className="text-muted-foreground">
                  Advanced features for power users
                </p>
              </div>

              <ul className="flex flex-col gap-3 flex-1">
                {premiumFeatures.map((feature) => (
                  <li key={feature} className="flex items-center gap-3">
                    <Check className="size-4 text-primary shrink-0" />
                    <span className="text-sm">
                      {feature}
                      {feature === 'Bank syncing' && (
                        <span className="ml-2 text-xs bg-primary/10 text-primary px-2 py-0.5 rounded-sm uppercase tracking-widest">
                          Coming Soon
                        </span>
                      )}
                    </span>
                  </li>
                ))}
              </ul>

              <Button size="lg" variant="outline" className="w-full" asChild>
                <Link href="/sign-up">
                  Join waitlist <ArrowRight className="size-4 ml-2" />
                </Link>
              </Button>
            </div>
          </div>
        </div>
      </section>

      {/* ── Feature Comparison ── */}
      <section className="bg-background py-24">
        <div className="max-w-6xl mx-auto px-6">
          <div className="flex flex-col items-center text-center gap-4 mb-12">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              Compare plans
            </p>
            <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
              Everything side by side
            </h2>
          </div>

          <div className="max-w-3xl mx-auto">
            {/* Table header */}
            <div className="grid grid-cols-3 gap-4 px-4 py-3 mb-2">
              <p className="text-sm font-medium text-muted-foreground">Feature</p>
              <p className="text-sm font-medium text-center">Free</p>
              <p className="text-sm font-medium text-center">Premium</p>
            </div>

            {/* Rows */}
            {comparisonRows.map((row, index) => (
              <div
                key={row.feature}
                className={`grid grid-cols-3 gap-4 px-4 py-4 rounded-sm ${
                  index % 2 === 0 ? 'bg-card' : 'bg-background'
                }`}
              >
                <p className="text-sm">{row.feature}</p>
                <div className="flex justify-center">
                  {row.free ? (
                    <Check className="size-4 text-primary" />
                  ) : (
                    <span className="text-muted-foreground text-sm">—</span>
                  )}
                </div>
                <div className="flex justify-center">
                  {row.premium ? (
                    <Check className="size-4 text-primary" />
                  ) : (
                    <span className="text-muted-foreground text-sm">—</span>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ── FAQ ── */}
      <section className="bg-card py-24">
        <div className="max-w-6xl mx-auto px-6">
          <div className="flex flex-col items-center text-center gap-4 mb-12">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              FAQ
            </p>
            <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
              Common questions
            </h2>
          </div>

          <div className="max-w-3xl mx-auto flex flex-col gap-2">
            {faqs.map((faq) => (
              <details
                key={faq.question}
                className="bg-card rounded-sm px-6 py-4 group"
              >
                <summary className="font-medium cursor-pointer hover:text-primary list-none flex items-center justify-between">
                  {faq.question}
                  <span className="text-muted-foreground text-lg leading-none group-open:rotate-45 transition-transform duration-200">
                    +
                  </span>
                </summary>
                <p className="text-muted-foreground mt-2 text-sm leading-relaxed">
                  {faq.answer}
                </p>
              </details>
            ))}
          </div>
        </div>
      </section>

      {/* ── Final CTA ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-8">
          <h2 className="text-3xl sm:text-5xl font-bold tracking-tight max-w-xl">
            Ready to get started?
          </h2>

          <Button size="lg" asChild>
            <Link href="/sign-up">
              Start for free <ArrowRight className="size-4 ml-2" />
            </Link>
          </Button>
        </div>
      </section>
    </>
  )
}
