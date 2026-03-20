import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { ArrowRight, Check, CalendarClock, LineChart, PiggyBank } from 'lucide-react'

export const metadata = {
  title: 'Autobudget — Put your budget on autopilot',
  description: 'Never worry about bills again. Autobudget calculates your perfect direct deposit split so every bill is covered automatically.',
}

export default function LandingPage() {
  return (
    <>
      {/* ── Hero ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-8">
          <p className="text-xs uppercase tracking-widest text-muted-foreground">
            The two-account method
          </p>

          <h1 className="text-5xl sm:text-7xl font-bold tracking-tighter max-w-3xl">
            Your budget,{' '}
            <span className="text-primary">on autopilot.</span>
          </h1>

          <p className="text-lg text-muted-foreground max-w-xl">
            Autobudget calculates the exact direct-deposit split that keeps every
            bill covered — automatically, every paycheck, forever.
          </p>

          <Button size="lg" asChild>
            <Link href="/sign-up">
              Get started free <ArrowRight className="size-4 ml-2" />
            </Link>
          </Button>

          {/* Product UI placeholder */}
          <div className="bg-card rounded-sm aspect-video w-full max-w-4xl mt-8 flex items-center justify-center">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              Dashboard preview
            </p>
          </div>
        </div>
      </section>

      {/* ── Pain / Solution 1 ── */}
      <section className="bg-card py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 grid md:grid-cols-2 gap-16 items-center">
          <div className="flex flex-col gap-6">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              Problem
            </p>
            <h2 className="text-3xl sm:text-5xl font-bold tracking-tight">
              Stop juggling due dates.
            </h2>
            <p className="text-lg text-muted-foreground">
              Keeping mental tabs on rent, utilities, subscriptions, and insurance
              is exhausting — and one missed bill can spiral fast. Autobudget&apos;s
              direct-deposit calculator does the math once so you never have to
              think about it again.
            </p>
          </div>

          <div className="bg-background rounded-sm aspect-video flex items-center justify-center">
            <div className="flex flex-col items-center gap-3 text-muted-foreground">
              <CalendarClock className="size-8 text-primary" />
              <p className="text-xs uppercase tracking-widest">
                DD calculator preview
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* ── Pain / Solution 2 ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 grid md:grid-cols-2 gap-16 items-center">
          <div className="bg-card rounded-sm aspect-video flex items-center justify-center order-last md:order-first">
            <div className="flex flex-col items-center gap-3 text-muted-foreground">
              <LineChart className="size-8 text-primary" />
              <p className="text-xs uppercase tracking-widest">
                Escrow projection preview
              </p>
            </div>
          </div>

          <div className="flex flex-col gap-6">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              Problem
            </p>
            <h2 className="text-3xl sm:text-5xl font-bold tracking-tight">
              See problems before they happen.
            </h2>
            <p className="text-lg text-muted-foreground">
              Surprise shortfalls don&apos;t have to be surprises. The 12-month
              escrow projection models your Bills account balance month by month,
              flagging any gaps weeks before they become overdrafts.
            </p>
          </div>
        </div>
      </section>

      {/* ── Pain / Solution 3 ── */}
      <section className="bg-card py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 grid md:grid-cols-2 gap-16 items-center">
          <div className="flex flex-col gap-6">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              Problem
            </p>
            <h2 className="text-3xl sm:text-5xl font-bold tracking-tight">
              Save without thinking about it.
            </h2>
            <p className="text-lg text-muted-foreground">
              Savings goals that depend on willpower usually fail. Autobudget folds
              your per-paycheck savings targets directly into your direct-deposit
              split so the money moves before you ever see it.
            </p>
          </div>

          <div className="bg-background rounded-sm aspect-video flex items-center justify-center">
            <div className="flex flex-col items-center gap-3 text-muted-foreground">
              <PiggyBank className="size-8 text-primary" />
              <p className="text-xs uppercase tracking-widest">
                Savings goals preview
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* ── Social Proof ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col gap-12">
          <div className="flex flex-col items-center text-center gap-4">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              What people are saying
            </p>
            <h2 className="text-3xl sm:text-5xl font-bold tracking-tight">
              Real households, real results.
            </h2>
          </div>

          <div className="grid sm:grid-cols-3 gap-6">
            {[
              {
                quote:
                  "I set up my direct-deposit split on a Tuesday. By Friday my paycheck hit and every bill was already covered. I haven't thought about it since.",
                name: 'Jamie R.',
                role: 'Freelance designer',
              },
              {
                quote:
                  "The escrow projection caught a gap two months before my annual insurance payment. Saved me from a really stressful situation.",
                name: 'Marcus T.',
                role: 'Software engineer',
              },
              {
                quote:
                  "I never thought a budgeting tool could actually make me feel less anxious about money. This one does.",
                name: 'Priya S.',
                role: 'Healthcare worker',
              },
            ].map((t) => (
              <div key={t.name} className="bg-accent rounded-sm p-8 flex flex-col gap-6">
                <p className="text-lg text-muted-foreground leading-relaxed">
                  &ldquo;{t.quote}&rdquo;
                </p>
                <div>
                  <p className="font-bold">{t.name}</p>
                  <p className="text-xs uppercase tracking-widest text-muted-foreground mt-1">
                    {t.role}
                  </p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ── Final CTA ── */}
      <section className="bg-card py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-8">
          <p className="text-xs uppercase tracking-widest text-muted-foreground">
            Get started today
          </p>

          <h2 className="text-3xl sm:text-5xl font-bold tracking-tight max-w-2xl">
            Ready to autopilot your budget?
          </h2>

          <ul className="flex flex-col gap-3 text-left">
            {[
              'Free to use — no credit card required',
              'No bank connection needed',
              'Works with any pay schedule',
              'Set up in under 5 minutes',
            ].map((item) => (
              <li key={item} className="flex items-center gap-3 text-lg text-muted-foreground">
                <Check className="size-5 text-primary shrink-0" />
                {item}
              </li>
            ))}
          </ul>

          <Button size="lg" asChild>
            <Link href="/sign-up">
              Get started free <ArrowRight className="size-4 ml-2" />
            </Link>
          </Button>
        </div>
      </section>
    </>
  )
}
