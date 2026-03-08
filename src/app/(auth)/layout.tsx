export default function AuthLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <div className="min-h-svh bg-gradient-to-br from-background via-background to-primary/5">
      {children}
    </div>
  )
}
