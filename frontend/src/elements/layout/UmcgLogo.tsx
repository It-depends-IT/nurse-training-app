import logo from '@/assets/images/umcg-logo.png';

/**
 * The UMCG wordmark. The source image has wide transparent margins, so it is cropped the same way as the
 * "UMCG / original wordmark crop" layer in the design: a 130×30 window onto a 298px wide image.
 */
export default function UmcgLogo() {
  return (
    <span className='relative block h-[30px] w-[130px] shrink-0 overflow-hidden'>
      <img
        src={logo}
        alt='UMCG'
        className='pointer-events-none absolute top-[-68.8px] left-[-78.5px] h-[167.33px] w-[298px] max-w-none object-contain'
      />
    </span>
  );
}
