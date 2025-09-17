import type { Post, Trend, Suggestion } from "../types/type";

export const posts: Post[] = [
  {
    id: "1",
    author: {
      name: "Desdeco",
      handle: "Nourmalanhn",
      avatar:
        "https://hebbkx1anhila5yf.public.blob.vercel-storage.com/image-qCLrPWn2TGQAwGm63d8lhwA0svp037.png",
    },
    text: "Hai sederhana apa yang bikin kalian emosi? sederhana tapi aku marah",
    image:
      "https://hebbkx1anhila5yf.public.blob.vercel-storage.com/image-qCLrPWn2TGQAwGm63d8lhwA0svp037.png",
    time: "Apr 7",
    comments: 42,
    retweets: 3000,
    likes: 12000,
    views: "159K",
  },
  {
    id: "2",
    author: {
      name: "BAZNAS",
      handle: "baznasIndonesia",
      avatar:
        "https://hebbkx1anhila5yf.public.blob.vercel-storage.com/image-qCLrPWn2TGQAwGm63d8lhwA0svp037.png",
    },
    text: "ZAKAT ONLINE BAZNAS. Mari tunaikan kewajiban zakat untuk membantu masyarakat Indonesia",
    time: "2h",
    comments: 5,
    retweets: 78,
    likes: 342,
    views: "12K",
  },
  {
    id: "3",
    author: {
      name: "Tech News",
      handle: "TechUpdates",
      avatar:
        "https://hebbkx1anhila5yf.public.blob.vercel-storage.com/image-qCLrPWn2TGQAwGm63d8lhwA0svp037.png",
    },
    text: "Breaking: New AI model can generate realistic images from text descriptions with unprecedented accuracy.",
    time: "4h",
    comments: 128,
    retweets: 1500,
    likes: 4200,
    views: "89K",
  },
  {
    id: "4",
    author: {
      name: "Travel Enthusiast",
      handle: "wanderlust",
      avatar:
        "https://hebbkx1anhila5yf.public.blob.vercel-storage.com/image-qCLrPWn2TGQAwGm63d8lhwA0svp037.png",
    },
    text: "Just discovered this hidden gem in Bali! The most beautiful sunset I've ever seen.",
    image:
      "https://hebbkx1anhila5yf.public.blob.vercel-storage.com/image-qCLrPWn2TGQAwGm63d8lhwA0svp037.png",
    time: "1d",
    comments: 87,
    retweets: 432,
    likes: 2100,
    views: "45K",
  },
];

export const trends: Trend[] = [
  {
    id: "1",
    category: "Politics · Trending",
    topic: "Trump",
    time: "Trending",
    posts: "1.5M",
  },
  {
    id: "2",
    category: "NCT Dream · Trending",
    topic: "#NCT드림",
    time: "Trending",
    posts: "234K",
  },
  {
    id: "3",
    category: "Trending in Indonesia",
    topic: "Pagi!",
    time: "Trending",
    posts: "9,874",
  },
  {
    id: "4",
    category: "Trending in Indonesia",
    topic: "#TeddysosokinspirasiI",
    time: "Trending",
    posts: "5,432",
  },
];

export const suggestions: Suggestion[] = [
  {
    id: "1",
    name: "Brawlhalla",
    handle: "Brawlhalla",
    avatar:
      "https://fisika.uad.ac.id/wp-content/uploads/blank-profile-picture-973460_1280.png",
  },
  {
    id: "2",
    name: "Peach",
    handle: "VTuber",
    avatar:
      "https://fisika.uad.ac.id/wp-content/uploads/blank-profile-picture-973460_1280.png",
  }
];
