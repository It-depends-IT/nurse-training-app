import { Burger, Drawer, Stack } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { Link, NavLink, useLocation } from 'react-router';
import CompanyLogo from '@/elements/layout/CompanyLogo.tsx';
import ReadingSettingsMenu from '@/elements/layout/ReadingSettingsMenu.tsx';
import { useAuth } from '@/providers/AuthProvider.tsx';
import { useHeaderTitleStore } from '@/stores/headerTitle.ts';
import classes from './AppHeader.module.css';

export interface HeaderLink {
  to: string;
  label: string;
  /** Only highlight the link on its own path, not on sub-paths. */
  end?: boolean;
  /** Other path prefixes that belong to this link, e.g. `/modules` for the "Modules" overview at `/`. */
  match?: string[];
}

interface AppHeaderProps {
  title: string;
  subtitle: string;
  homeTo: string;
  links: HeaderLink[];
}

/** The "App header" component of the design: wordmark, section name, navigation, reading settings and logout. */
export default function AppHeader({ title, subtitle, homeTo, links }: AppHeaderProps) {
  const { logout } = useAuth();
  const [menuOpened, menu] = useDisclosure(false);
  const pageTitle = useHeaderTitleStore((state) => state.title);
  const { pathname } = useLocation();

  const navigation = links.map((link) => {
    // A section that lives under another path than its link (the modules at `/modules/…`, linked from `/`)
    if (link.match?.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`))) {
      return (
        <Link key={link.to} to={link.to} className={`${classes.link} active`} aria-current='page' onClick={menu.close}>
          {link.label}
        </Link>
      );
    }

    return (
      <NavLink key={link.to} to={link.to} end={link.end} className={classes.link} onClick={menu.close}>
        {link.label}
      </NavLink>
    );
  });

  return (
    <header className={classes.header}>
      <div className={classes.inner}>
        <Link to={homeTo} className={classes.brand}>
          <CompanyLogo />
          <span className='flex min-w-0 flex-col leading-normal'>
            <span className='truncate font-semibold'>{pageTitle ?? title}</span>
            <span className='truncate text-sm text-ink-secondary'>{subtitle}</span>
          </span>
        </Link>

        <nav aria-label='Hoofdmenu' className={classes.nav}>
          {navigation}
        </nav>

        <div className={classes.actions}>
          <ReadingSettingsMenu />
          <button type='button' className={classes.link} onClick={logout}>
            Uitloggen
          </button>
        </div>

        <Burger
          className={classes.burger}
          opened={menuOpened}
          onClick={menu.toggle}
          aria-label='Menu openen'
          size='sm'
        />
      </div>

      <Drawer opened={menuOpened} onClose={menu.close} position='right' title='Menu' size='xs'>
        <Stack gap='xs'>
          {navigation}
          <ReadingSettingsMenu />
          <button type='button' className={classes.link} onClick={logout}>
            Uitloggen
          </button>
        </Stack>
      </Drawer>
    </header>
  );
}
