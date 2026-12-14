import type { InputHTMLAttributes } from 'react';

import { FieldError } from './FieldError';

interface FormInputProps extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    error?: string;
}

export function FormInput({ label, error, className = '', ...props }: FormInputProps) {
    return (
        <div>
            <label className="block text-xs font-medium text-stone-700">{label}</label>
            <input
                {...props}
                className={`mt-1 w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm text-stone-900 focus:border-slate-900 focus:ring-2 focus:ring-slate-900/10 focus:outline-none ${className}`}
            />
            <FieldError message={error} />
        </div>
    );
}
