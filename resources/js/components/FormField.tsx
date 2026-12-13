import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from '@ui-sdk/react/field';
import type { ReactNode } from 'react';

export default function FormField({
  name,
  label,
  description,
  error,
  children,
}: {
  name: string;
  label: string;
  description?: string;
  error?: string;
  children: ReactNode;
}) {
  return (
    <Field
      name={name}
      invalid={error ? true : undefined}
      className="flex flex-col gap-1.5"
    >
      <FieldLabel className="text-sm font-medium text-stone-800">
        {label}
      </FieldLabel>
      {children}
      {description && (
        <FieldDescription className="text-xs text-stone-500">
          {description}
        </FieldDescription>
      )}
      <FieldError className="text-xs font-medium text-red-600">
        {error}
      </FieldError>
    </Field>
  );
}
