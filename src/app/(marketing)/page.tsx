import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { ArrowRight, Banknote, CheckCircle2, DollarSign, ShieldCheck, Sparkles, TrendingUp, Zap } from 'lucide-react'

export default function LandingPage() {
  return (
    <div className="flex min-h-svh flex-col">
      {/* Header */}
      <header className="border-b px-6 py-4 flex items-center justify-between sticky top-0 bg-background/95 backdrop-blur-sm z-40 shadow-xs">
        <span className="font-bold text-lg text-primary">Autobudget</span>
        <div className="flex items-center gap-3">
          <Button variant="ghost" asChild>
            <Link href="/sign-in">Sign in</Link>
          </Button>
          <Button asChild>
            <Link href="/sign-up">Get started</Link>
          </Button>
        </div>
      </header>

      <main className="flex-1">
        {/* Hero */}
        <section className="relative flex flex-col items-center justify-center text-center px-6 py-24 gap-6 overflow-hidden">
          <div className="absolute inset-0 bg-gradient-to-b from-primary/5 via-transparent to-transparent" />
          <div className="relative inline-flex items-center gap-2 rounded-full border bg-muted/60 px-4 py-1.5 text-sm text-muted-foreground mb-2">
            <Sparkles className="size-3.5" />
            The two-account method
          </div>
          <h1 className="relative text-4xl sm:text-6xl font-bold tracking-tight max-w-2xl">
            Put your budget{' '}
            <span className="text-primary">on autopilot.</span>
          </h1>
          <p className="relative text-muted-foreground text-lg max-w-xl">
            Autobudget calculates exactly how much to direct deposit to a dedicated Bills account
            every paycheck — so every bill is covered automatically, forever.
          </p>
          <div className="relative flex items-center gap-3">
            <Button size="lg" asChild>
              <Link href="/sign-up">
                Start for free <ArrowRight className="size-4 ml-1" />
              </Link>
            </Button>
            <Button size="lg" variant="outline" asChild>
              <Link href="#the-method">How it works</Link>
            </Button>
          </div>
        </section>

        {/* The Method */}
        <section id="the-method" className="border-t bg-muted/30 px-6 py-20">
          <div className="mx-auto max-w-3xl space-y-10">
            <div className="text-center space-y-3">
              <h2 className="text-3xl font-bold">The Method</h2>
              <p className="text-muted-foreground text-lg max-w-xl mx-auto">
                One simple idea: keep your bills money completely separate from your spending money.
              </p>
            </div>

            <div className="grid sm:grid-cols-2 gap-6">
              <div className="rounded-xl border bg-background p-6 space-y-3 transition-all duration-200 hover:shadow-md hover:-translate-y-0.5">
                <div className="size-10 rounded-full bg-blue-100 dark:bg-blue-950 flex items-center justify-center">
                  <Banknote className="size-5 text-blue-600 dark:text-blue-400" />
                </div>
                <h3 className="font-semibold text-lg">Bills Account</h3>
                <p className="text-sm text-muted-foreground">
                  A dedicated checking account that only pays bills. Each paycheck, a precise
                  split lands here — just enough to cover every recurring expense, spread evenly
                  over your pay periods. Never touch this money for anything else.
                </p>
              </div>

              <div className="rounded-xl border bg-background p-6 space-y-3 transition-all duration-200 hover:shadow-md hover:-translate-y-0.5">
                <div className="size-10 rounded-full bg-green-100 dark:bg-green-950 flex items-center justify-center">
                  <DollarSign className="size-5 text-green-600 dark:text-green-400" />
                </div>
                <h3 className="font-semibold text-lg">Spending Account</h3>
                <p className="text-sm text-muted-foreground">
                  The rest of your paycheck lands here. Groceries, gas, dining, fun — spend it
                  freely. When it&apos;s gone, it&apos;s gone. No mental math. No guilt. Bills
                  are already handled.
                </p>
              </div>
            </div>
          </div>
        </section>

        {/* How it Works */}
        <section className="border-t px-6 py-20">
          <div className="mx-auto max-w-3xl space-y-10">
            <div className="text-center space-y-3">
              <h2 className="text-3xl font-bold">How it works</h2>
              <p className="text-muted-foreground">Set it up once. Let it run forever.</p>
            </div>

            <ol className="space-y-6">
              {[
                {
                  step: '1',
                  title: 'Add your bills',
                  description: 'Enter each recurring bill — rent, utilities, subscriptions, insurance — with its amount and frequency. Quarterly? Annual? Autobudget handles it.',
                },
                {
                  step: '2',
                  title: 'Get your DD number',
                  description: 'Autobudget calculates exactly how much to direct deposit to your Bills account each paycheck. That one number is all you need.',
                },
                {
                  step: '3',
                  title: 'Set your direct deposit split',
                  description: 'Log into your employer\'s payroll portal once and split your direct deposit: DD amount → Bills account, everything else → Spending account.',
                },
                {
                  step: '4',
                  title: 'Done. Every bill is covered.',
                  description: 'Bills auto-pay from the Bills account. Your spending account resets every paycheck. No more spreadsheets, no more "did I save enough for the electric bill?"',
                },
              ].map(item => (
                <li key={item.step} className="flex gap-5">
                  <div className="flex-shrink-0 size-9 rounded-full bg-primary text-primary-foreground flex items-center justify-center font-bold text-sm transition-transform hover:scale-110">
                    {item.step}
                  </div>
                  <div className="pt-0.5 space-y-1">
                    <h3 className="font-semibold">{item.title}</h3>
                    <p className="text-sm text-muted-foreground">{item.description}</p>
                  </div>
                </li>
              ))}
            </ol>
          </div>
        </section>

        {/* Why it Works */}
        <section className="border-t bg-muted/30 px-6 py-20">
          <div className="mx-auto max-w-3xl space-y-10">
            <div className="text-center space-y-3">
              <h2 className="text-3xl font-bold">Why it works</h2>
              <p className="text-muted-foreground max-w-lg mx-auto">
                The two-account method removes the hardest part of budgeting: willpower.
              </p>
            </div>

            <div className="grid sm:grid-cols-3 gap-6">
              {[
                {
                  icon: Zap,
                  title: 'Automatic by design',
                  description: 'Money moves before you see it. Bills are funded the moment your paycheck hits — no decisions required.',
                },
                {
                  icon: ShieldCheck,
                  title: 'No overdraft surprises',
                  description: 'The escrow calculator projects your Bills account months forward and warns you before any gap becomes a problem.',
                },
                {
                  icon: TrendingUp,
                  title: 'Savings without effort',
                  description: 'Build a bills buffer for peace of mind. Autobudget factors it into your DD split so saving is also automatic.',
                },
              ].map(item => (
                <div key={item.title} className="flex flex-col gap-3">
                  <div className="size-10 rounded-full bg-primary/10 flex items-center justify-center">
                    <item.icon className="size-5 text-primary" />
                  </div>
                  <h3 className="font-medium">{item.title}</h3>
                  <p className="text-sm text-muted-foreground">{item.description}</p>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* CTA */}
        <section className="border-t px-6 py-20 bg-gradient-to-b from-transparent to-primary/5">
          <div className="mx-auto max-w-xl text-center space-y-6">
            <div className="space-y-3">
              <h2 className="text-3xl font-bold">Ready to autopilot your budget?</h2>
              <p className="text-muted-foreground">
                Set up takes about 5 minutes. No credit card required.
              </p>
            </div>
            <ul className="text-sm text-muted-foreground space-y-2 text-left inline-block">
              {[
                'Free to use',
                'No bank connection required',
                'Works with any pay schedule',
                'Built for real households',
              ].map(item => (
                <li key={item} className="flex items-center gap-2">
                  <CheckCircle2 className="size-4 text-primary shrink-0" />
                  {item}
                </li>
              ))}
            </ul>
            <div>
              <Button size="lg" asChild>
                <Link href="/sign-up">
                  Get started for free <ArrowRight className="size-4 ml-1" />
                </Link>
              </Button>
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t px-6 py-6 text-center text-sm text-muted-foreground">
        © {new Date().getFullYear()} Autobudget
      </footer>
    </div>
  )
}
