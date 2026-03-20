'use client'

import Link from 'next/link'
import { useState } from 'react'
import { usePathname, useRouter } from 'next/navigation'
import { LayoutDashboard, ListChecks, PiggyBank, Calculator, Settings, LogOut, Menu, X } from 'lucide-react'
import { authClient } from '@/lib/auth-client'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

const navItems = [
  { href: '/app',          label: 'Dashboard',  icon: LayoutDashboard },
  { href: '/app/bills',    label: 'Bills',       icon: ListChecks },
  { href: '/app/goals',    label: 'Goals',       icon: PiggyBank },
  { href: '/app/escrow',   label: 'Escrow Calc', icon: Calculator },
  { href: '/app/settings', label: 'Settings',    icon: Settings },
]

export function TopNav() {
  const pathname = usePathname()
  const router = useRouter()
  const [mobileOpen, setMobileOpen] = useState(false)

  async function handleSignOut() {
    await authClient.signOut()
    router.push('/sign-in')
  }

  return (
    <header className="bg-muted/95 backdrop-blur-lg sticky top-0 z-40">
      <div className="container mx-auto flex h-14 items-center gap-6 px-4">
        <Link href="/app" className="text-base font-bold tracking-tight shrink-0 text-primary">
          Autobudget
        </Link>

        <nav className="hidden sm:flex items-center gap-1 flex-1">
          {navItems.map(item => {
            const isActive = pathname === item.href
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm transition-colors ${
                  isActive
                    ? 'bg-surface-bright font-medium text-primary'
                    : 'text-muted-foreground hover:bg-surface-bright hover:text-foreground'
                }`}
              >
                <item.icon className="size-3.5" />
                {item.label}
              </Link>
            )
          })}
        </nav>

        <div className="ml-auto flex items-center gap-2">
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="sm" className="shrink-0 hidden sm:inline-flex">
                <LogOut className="size-3.5 mr-1.5" />
                Account
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={handleSignOut} className="cursor-pointer">
                <LogOut className="size-3.5 mr-2" />
                Sign out
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>

          <Button variant="ghost" size="icon" className="sm:hidden" onClick={() => setMobileOpen(!mobileOpen)}>
            {mobileOpen ? <X className="size-5" /> : <Menu className="size-5" />}
          </Button>
        </div>
      </div>

      {mobileOpen && (
        <nav className="sm:hidden bg-card px-4 py-3 space-y-1 text-sm">
          {navItems.map(item => {
            const isActive = pathname === item.href
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-2 rounded-md px-3 py-2 transition-colors ${
                  isActive
                    ? 'bg-surface-bright font-medium text-primary'
                    : 'text-muted-foreground hover:bg-surface-bright hover:text-foreground'
                }`}
                onClick={() => setMobileOpen(false)}
              >
                <item.icon className="size-4" />
                {item.label}
              </Link>
            )
          })}
          <div className="pt-2 border-t border-border">
            <button
              onClick={() => { setMobileOpen(false); handleSignOut() }}
              className="flex items-center gap-2 rounded-md px-3 py-2 text-muted-foreground hover:bg-surface-bright hover:text-foreground w-full transition-colors"
            >
              <LogOut className="size-4" />
              Sign out
            </button>
          </div>
        </nav>
      )}
    </header>
  )
}
