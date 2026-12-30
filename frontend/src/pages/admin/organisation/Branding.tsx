import { ColorInput } from '@mantine/core';
import { useState } from 'react';
import type { CompanyBranding } from '@/lib/types/api.ts';
import { brandingsApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import ImageField, { type ImageValue } from '@/elements/input/ImageField.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { confirm } from '@/lib/confirm.ts';
import { useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';
import { useAuth, useCurrentUser } from '@/providers/AuthProvider.tsx';

const HEX_COLOR = /^#[0-9a-f]{6}$/i;
/** The colours of the design, which apply without a branding. */
const DEFAULTS = { primary_color: '#b54708', secondary_color: '#ffe3c7' };

/** "Huisstijl": the colours and logo of the user's company, for the app, emails and certificates. */
export default function Branding() {
  const user = useCurrentUser();
  const brandings = useCmsList('company-brandings', brandingsApi);

  return (
    <QueryBoundary queries={[brandings]}>
      {() => {
        const branding = brandings.data!.find((item) => item.company_uuid === user.company_uuid);
        return <BrandingForm key={branding?.uuid ?? 'new'} branding={branding} />;
      }}
    </QueryBoundary>
  );
}

function BrandingForm({ branding }: { branding: CompanyBranding | undefined }) {
  const user = useCurrentUser();
  const { refreshUser } = useAuth();
  const { create, update, remove } = useCmsMutations(brandingsApi, {
    saved: 'Huisstijl opgeslagen.',
    removed: 'De standaard huisstijl is hersteld.',
  });
  const [colors, setColors] = useState({
    primary_color: branding?.primary_color ?? DEFAULTS.primary_color,
    secondary_color: branding?.secondary_color ?? DEFAULTS.secondary_color,
  });
  const [logo, setLogo] = useState<ImageValue | null>(
    branding?.logo_asset_uuid ? { uuid: branding.logo_asset_uuid, url: branding.logo_asset?.url } : null,
  );
  const readOnly = !can(user, 'COMPANY_BRANDING', 'WRITE');
  const valid = HEX_COLOR.test(colors.primary_color) && HEX_COLOR.test(colors.secondary_color);

  const save = async () => {
    const body = { company_uuid: user.company_uuid, ...colors, logo_asset_uuid: logo?.uuid ?? null };
    if (branding) await update.mutateAsync({ id: branding.uuid, body });
    else await create.mutateAsync(body);
    // The app takes its colours and logo from the current user
    await refreshUser();
  };

  const reset = async () => {
    const confirmed = await confirm({
      title: 'Standaard huisstijl herstellen',
      message: 'De eigen kleuren en het logo worden niet meer gebruikt.',
      confirmLabel: 'Herstellen',
      danger: true,
    });
    if (!confirmed || !branding) return;
    await remove.mutateAsync(branding.uuid);
    await refreshUser();
  };

  return (
    <Card padding='lg' className='flex max-w-3xl flex-col gap-5'>
      <div>
        <h2 className='text-xl font-semibold'>Huisstijl</h2>
        <p className='text-sm text-ink-secondary'>Gebruikt in de app, in e-mails en op certificaten.</p>
      </div>
      <div className='grid gap-4 sm:grid-cols-2'>
        <ColorInput
          label='Hoofdkleur'
          description='Knoppen en links.'
          size='md'
          readOnly={readOnly}
          error={HEX_COLOR.test(colors.primary_color) ? null : 'Vul een kleur in zoals #1a2b3c.'}
          value={colors.primary_color}
          onChange={(primary_color) => setColors((current) => ({ ...current, primary_color }))}
        />
        <ColorInput
          label='Tweede kleur'
          description='Achtergrond van uitgelichte vlakken.'
          size='md'
          readOnly={readOnly}
          error={HEX_COLOR.test(colors.secondary_color) ? null : 'Vul een kleur in zoals #1a2b3c.'}
          value={colors.secondary_color}
          onChange={(secondary_color) => setColors((current) => ({ ...current, secondary_color }))}
        />
      </div>
      <ImageField
        label='Logo'
        description='PNG, JPEG, GIF of WebP van maximaal 10 MB.'
        value={logo}
        onChange={setLogo}
        companyId={user.company_uuid}
        collection='logos'
        readOnly={readOnly}
      />
      {!readOnly && (
        <div className='flex flex-wrap justify-end gap-3'>
          {branding && (
            <Button variant='danger' onClick={reset} loading={remove.isPending}>
              Standaard herstellen
            </Button>
          )}
          <Button onClick={save} disabled={!valid} loading={create.isPending || update.isPending}>
            Opslaan
          </Button>
        </div>
      )}
    </Card>
  );
}
