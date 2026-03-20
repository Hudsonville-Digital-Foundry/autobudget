import Link from 'next/link'

export function MarketingFooter() {
  return (
    <footer className="bg-surface-lowest py-12 px-6">
      <div className="mx-auto max-w-6xl flex flex-col sm:flex-row items-center justify-between gap-6 text-sm text-muted-foreground">
        <span className="font-bold text-primary">Autobudget</span>
        <nav className="flex gap-6">
          <Link href="/method" className="hover:text-foreground transition-colors">The Method</Link>
          <Link href="/pricing" className="hover:text-foreground transition-colors">Pricing</Link>
          <Link href="/sign-in" className="hover:text-foreground transition-colors">Sign In</Link>
        </nav>
        <span>&copy; {new Date().getFullYear()} Autobudget</span>
      </div>
    </footer>
  )
}
