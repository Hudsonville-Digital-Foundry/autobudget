CREATE TYPE "public"."bill_frequency" AS ENUM('weekly', 'bi-weekly', 'semi-monthly', 'monthly', 'quarterly', 'semi-annual', 'annual');--> statement-breakpoint
CREATE TYPE "public"."buffer_goal_type" AS ENUM('flat', 'months');--> statement-breakpoint
CREATE TYPE "public"."payroll_frequency" AS ENUM('weekly', 'bi-weekly', 'semi-monthly', 'monthly');--> statement-breakpoint
CREATE TABLE "bills" (
	"id" text PRIMARY KEY NOT NULL,
	"user_id" text NOT NULL,
	"name" text NOT NULL,
	"biller" text,
	"amount" numeric(10, 2) NOT NULL,
	"frequency" "bill_frequency" NOT NULL,
	"due_day" integer NOT NULL,
	"due_months" integer[],
	"start_date" date NOT NULL,
	"is_active" boolean DEFAULT true NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	"updated_at" timestamp DEFAULT now() NOT NULL
);
--> statement-breakpoint
CREATE TABLE "buffer_goals" (
	"id" text PRIMARY KEY NOT NULL,
	"user_id" text NOT NULL,
	"goal_type" "buffer_goal_type" NOT NULL,
	"goal_value" numeric(10, 2) NOT NULL,
	"contribution_per_paycheck" numeric(10, 2) NOT NULL,
	"current_balance" numeric(10, 2) DEFAULT '0' NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	"updated_at" timestamp DEFAULT now() NOT NULL,
	CONSTRAINT "buffer_goals_user_id_unique" UNIQUE("user_id")
);
--> statement-breakpoint
CREATE TABLE "payroll_settings" (
	"id" text PRIMARY KEY NOT NULL,
	"user_id" text NOT NULL,
	"frequency" "payroll_frequency" NOT NULL,
	"next_pay_date" date NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	"updated_at" timestamp DEFAULT now() NOT NULL,
	CONSTRAINT "payroll_settings_user_id_unique" UNIQUE("user_id")
);
--> statement-breakpoint
ALTER TABLE "bills" ADD CONSTRAINT "bills_user_id_user_id_fk" FOREIGN KEY ("user_id") REFERENCES "public"."user"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "buffer_goals" ADD CONSTRAINT "buffer_goals_user_id_user_id_fk" FOREIGN KEY ("user_id") REFERENCES "public"."user"("id") ON DELETE cascade ON UPDATE no action;--> statement-breakpoint
ALTER TABLE "payroll_settings" ADD CONSTRAINT "payroll_settings_user_id_user_id_fk" FOREIGN KEY ("user_id") REFERENCES "public"."user"("id") ON DELETE cascade ON UPDATE no action;