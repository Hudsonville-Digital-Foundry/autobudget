/** The Autobudget mark: three rising bars on a line, as in public/favicon.svg and brand/. */
export default function Logo({ className = 'size-6' }: { className?: string }) {
    return (
        <svg viewBox="0 0 32 32" aria-hidden="true" className={className}>
            <rect width="32" height="32" rx="7" className="fill-primary" />
            <path
                d="M9 23h14M11 23v-5M16 23v-9M21 23v-13"
                className="stroke-primary-foreground"
                fill="none"
                strokeWidth="2.6"
                strokeLinecap="round"
            />
        </svg>
    );
}
