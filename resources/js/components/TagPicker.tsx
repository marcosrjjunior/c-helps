import {
    Combobox,
    ComboboxChip,
    ComboboxChipRemove,
    ComboboxChips,
    ComboboxContent,
    ComboboxCreate,
    ComboboxInput,
    ComboboxItem,
    ComboboxItemIndicator,
    ComboboxList,
    ComboboxValue,
} from '@ui-sdk/react/combobox';
import { useState } from 'react';

import { Check, Close, Plus } from '@/components/Icons';

const MAX_TAGS = 5;

export function normalizeTag(name: string) {
    return name.trim().toLowerCase().split(/\s+/).join('-');
}

export default function TagPicker({ available, initial = [] }: { available: string[]; initial?: string[] }) {
    const [options, setOptions] = useState(available);
    const [value, setValue] = useState<string[]>(initial);

    return (
        <Combobox
            multiple
            name="tags[]"
            value={value}
            onValueChange={(next) => setValue(next as string[])}
            maxSelected={MAX_TAGS}
        >
            <ComboboxChips className="flex min-h-10 w-full flex-wrap items-center gap-1.5 rounded-lg border border-stone-300 bg-white px-2 py-1.5 shadow-xs focus-within:border-brand-500 focus-within:ring-2 focus-within:ring-brand-100">
                <ComboboxValue>
                    {(state) =>
                        (state.value as string[]).map((tag) => (
                            <ComboboxChip
                                key={tag}
                                value={tag}
                                className="inline-flex items-center gap-1 rounded-md bg-brand-50 py-0.5 pr-1 pl-2 text-xs font-medium text-brand-700 ring-1 ring-brand-100"
                            >
                                {tag}
                                <ComboboxChipRemove
                                    aria-label={`Remove ${tag}`}
                                    className="rounded p-0.5 hover:bg-brand-100"
                                >
                                    <Close className="size-3" />
                                </ComboboxChipRemove>
                            </ComboboxChip>
                        ))
                    }
                </ComboboxValue>
                <ComboboxInput
                    placeholder={value.length ? 'Add another…' : 'e.g. laravel, deploy, postgres'}
                    className="min-w-32 flex-1 border-0 bg-transparent px-1 py-1 text-sm outline-none"
                />
            </ComboboxChips>
            <ComboboxContent>
                <ComboboxList>
                    {options.map((tag) => (
                        <ComboboxItem key={tag} value={tag}>
                            {tag}
                            <ComboboxItemIndicator>
                                <Check className="size-4" />
                            </ComboboxItemIndicator>
                        </ComboboxItem>
                    ))}
                    <ComboboxCreate
                        minLength={2}
                        onCreate={(query) => {
                            const tag = normalizeTag(query);
                            setOptions((list) => (list.includes(tag) ? list : [...list, tag]));
                            setValue((list) => (list.includes(tag) ? list : [...list, tag]));
                        }}
                    >
                        {(state) => (
                            <>
                                <Plus className="size-4" />
                                Create “{normalizeTag(state.query)}”
                            </>
                        )}
                    </ComboboxCreate>
                </ComboboxList>
            </ComboboxContent>
        </Combobox>
    );
}
