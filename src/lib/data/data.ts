type Route = string | URL;

type Link = {
  content: string;
};
type InternalLink = Link & {
  href: Route;
};
type ExternalLink = Link & {
  href: string;
};

type Metrics = {
  downloads: number | null;
  stars: number;
  forks: number;
};

type Project = {
  name: string;
  url: string;
  description: string;
  metrics: Metrics;
  technologies: string[];
};

export const sections: InternalLink[] = [
  {
    content: "home",
    href: "/",
  },
  {
    content: "projects",
    href: "/projects",
  },
  {
    content: "oss",
    href: "/oss",
  },
  {
    content: "about",
    href: "/about",
  },
] as const;

export const projects: Project[] = [
  {
    name: "ditto",
    url: "https://ditto.arvingarcia.com",
    description:
      "a system-wide and cross-platform ascii keyboard visualizer and keycaster.",
    metrics: {
      downloads: 160,
      stars: 120,
      forks: 2,
    },
    technologies: ["go", "nix"],
  },
  {
    name: "uxie",
    url: "https://uxie.arvingarcia.com",
    description:
      "a web and cli-based spaced repetition platform for programmers.",
    metrics: {
      downloads: null,
      stars: 1,
      forks: 0,
    },
    technologies: ["sveltekit", "typescript", "go"],
  },
  {
    name: "portfolio",
    url: "https://github.com/arvingarciabtw/portfolio",
    description:
      "this keyboard-first personal site inspired by a terminal user interface.",
    metrics: {
      downloads: null,
      stars: 2,
      forks: 0,
    },
    technologies: ["sveltekit", "typescript", "deno"],
  },
  {
    name: "gitlarp",
    url: "https://github.com/arvingarciabtw/gitlarp",
    description:
      "a simple pet project for semi-automating your git commits.",
    metrics: {
      downloads: null,
      stars: 1,
      forks: 0,
    },
    technologies: ["go"],
  },
] as const;

export const oss: Project[] = [
  {
    name: "the odin project",
    url: "https://www.theodinproject.com/",
    description:
      "a free full stack curriculum supported by a passionate open source community.",
    metrics: {
      downloads: null,
      stars: 13100,
      forks: 16800,
    },
    technologies: ["javascript", "ruby"],
  },
  {
    name: "bettergov",
    url: "https://bettergov.ph",
    description:
      "volunteer-led tech initiative making government transparent, efficient, and accessible.",
    metrics: {
      downloads: null,
      stars: 530,
      forks: 270,
    },
    technologies: ["typescript", "react"],
  },
  {
    name: "bettercalapan",
    url: "https://bettercalapan.org",
    description:
      "open-source lgu initiative for providing better digital services to calapan city.",
    metrics: {
      downloads: null,
      stars: 1,
      forks: 0,
    },
    technologies: ["sveltekit", "typescript", "mdsvex"],
  },
];

export const socials: ExternalLink[] = [
  {
    content: "github",
    href: "https://github.com/arvingarciabtw",
  },
  {
    content: "contact@arvingarcia.com",
    href: "mailto:contact@arvingarcia.com",
  },
];

export const philosophies: ExternalLink[] = [
  {
    content: "care about your craft",
    href:
      "https://pragprog.com/tips/#:~:text=Care%20About%20Your,doing%20it%20well%3F",
  },
  {
    content: "the unix philosophy",
    href: "https://en.wikipedia.org/wiki/Unix_philosophy",
  },
  {
    content: "be grug-brained",
    href: "https://grugbrain.dev/",
  },
];

export const software: ExternalLink[] = [
  {
    content: "linux",
    href: "https://www.linux.org",
  },
  {
    content: "nixos",
    href: "https://nixos.org",
  },
  {
    content: "niri",
    href: "https://niri-wm.github.io/niri/",
  },
  {
    content: "noctalia",
    href: "https://noctalia.dev",
  },
  {
    content: "ghostty",
    href: "https://ghostty.org",
  },
  {
    content: "neovim",
    href: "https://neovim.io",
  },
];

export const games: ExternalLink[] = [
  {
    content: "hollow knight",
    href: "https://www.hollowknight.com",
  },
  {
    content: "hades",
    href: "https://www.supergiantgames.com/games/hades/",
  },
  {
    content: "pokemon",
    href: "https://www.pokemon.com/us",
  },
  {
    content: "gta: san andreas",
    href: "https://www.rockstargames.com/games/SanAndreas",
  },
  {
    content: "assassin's creed",
    href: "https://www.ubisoft.com/en-us/game/assassins-creed",
  },
];

export const music: ExternalLink[] = [
  {
    content: "twenty one pilots",
    href: "https://open.spotify.com/artist/3YQKmKGau1PzlVlkL1iodx",
  },
  {
    content: "quadeca",
    href: "https://open.spotify.com/artist/3zz52ViyCBcplK0ftEVPSS",
  },
  {
    content: "tsubi club",
    href: "https://open.spotify.com/artist/6fHEaFnFgMxMAtDt7mFoQ3",
  },
  {
    content: "cavetown",
    href: "https://open.spotify.com/artist/2hR4h1Cao2ueuI7Cx9c7V8",
  },
  {
    content: "internet girl",
    href: "https://open.spotify.com/artist/2eVTKG3Z5bbKk2OWMIe3iL",
  },
];

export const conditions: ExternalLink[] = [
  {
    content: "astigmatism",
    href: "https://www.webmd.com/eye-health/astigmatism-eyes",
  },
  {
    content: "bronchial asthma",
    href: "https://www.webmd.com/asthma/bronchial-asthma",
  },
];
