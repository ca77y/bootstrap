import type { ButtonHTMLAttributes } from "react";

import { cn } from "@/lib/utils";

type JButtonProps = ButtonHTMLAttributes<HTMLButtonElement>;

export const JButton = ({ className, type = "button", ...props }: JButtonProps) => {
  return (
    <button
      className={cn(
        "cursor-pointer select-none rounded border-2 border-slate-900",
        "bg-[#c41e3a] px-6 py-2.5 text-sm font-bold uppercase tracking-wider text-white",
        "shadow-[3px_3px_0_#0f172a] transition",
        "hover:translate-x-[2px] hover:translate-y-[2px] hover:shadow-[1px_1px_0_#0f172a]",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-900 focus-visible:ring-offset-2",
        "disabled:cursor-not-allowed disabled:opacity-50",
        className,
      )}
      type={type}
      {...props}
    />
  );
};
