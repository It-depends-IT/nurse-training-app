import { FileButton } from '@mantine/core';
import { useMutation } from '@tanstack/react-query';
import { ASSET_TYPES, MAX_ASSET_SIZE, uploadAsset } from '@/api/cms/assets.ts';
import Button from '@/elements/buttons/Button.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { notify } from '@/lib/notify.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';

export interface ImageValue {
  uuid: string;
  /** Missing when the user may not read assets. */
  url?: string;
}

interface ImageFieldProps {
  label: string;
  description?: string;
  value: ImageValue | null;
  onChange: (value: ImageValue | null) => void;
  /** The company the uploaded image belongs to. */
  companyId: string;
  /** Groups the assets, like `logos`. */
  collection: string;
  readOnly?: boolean;
}

/** Uploads an image right away; the form that holds the field stores its uuid when it is saved. */
export default function ImageField({
  label,
  description,
  value,
  onChange,
  companyId,
  collection,
  readOnly = false,
}: ImageFieldProps) {
  const user = useCurrentUser();
  const upload = useMutation({
    mutationFn: (file: File) => uploadAsset(companyId, collection, file),
    onSuccess: (asset) => onChange({ uuid: asset.uuid, url: asset.url }),
    onError: notify.apiError,
  });

  const onFile = (file: File | null) => {
    if (!file) return;
    if (file.size > MAX_ASSET_SIZE) {
      notify.error('Het bestand is te groot (maximaal 10 MB).');
      return;
    }
    upload.mutate(file);
  };

  if (readOnly && !value) return null;

  return (
    <div role='group' aria-label={label}>
      <p className='mb-1 text-sm font-semibold'>{label}</p>
      {description && <p className='mb-2 text-sm text-ink-secondary'>{description}</p>}
      {value &&
        (value.url ? (
          <img
            src={value.url}
            alt={label}
            className='mb-3 max-h-[200px] max-w-full rounded-[var(--radius-s)] border border-line'
          />
        ) : (
          <p className='mb-3 text-sm text-ink-secondary'>Er is een afbeelding ingesteld.</p>
        ))}
      {!readOnly && (
        <div className='flex flex-wrap gap-2'>
          {can(user, 'ASSETS', 'WRITE') && (
            <FileButton accept={ASSET_TYPES} onChange={onFile}>
              {(props) => (
                <Button {...props} variant='secondary' size='sm' loading={upload.isPending}>
                  {value ? 'Andere afbeelding kiezen' : 'Afbeelding kiezen'}
                </Button>
              )}
            </FileButton>
          )}
          {value && (
            <Button variant='danger' size='sm' onClick={() => onChange(null)}>
              Afbeelding weghalen
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
