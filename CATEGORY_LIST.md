Here is a comprehensive hierarchical list of YouTube categories designed for semantic classification (like XLM-RoBERTa).

These are structured using **X.Y indexing**, where **X** is the Broad Category (conceptually similar to YouTube's API categories) and **Y** is the Specific Niche (what the content is actually about).

### 1. Finance, Business & Economics
*   **1.1** Personal Finance & Budgeting
*   **1.2** Investing & Stock Market (Dividends, ETFs)
*   **1.3** Cryptocurrency, Web3 & Blockchain
*   **1.4** Entrepreneurship & Startups
*   **1.5** Real Estate Investing
*   **1.6** Economics & Global Markets
*   **1.7** Digital Marketing & E-commerce
*   **1.8** Career Advice & Productivity

### 2. Gaming & Esports
*   **2.1** Let’s Play & Walkthroughs
*   **2.2** Competitive Esports & Tournaments
*   **2.3** Game Reviews & Journalism
*   **2.4** Speedrunning & High-Level Gameplay
*   **2.5** Minecraft & Sandbox Games
*   **2.6** MMORPGs & Strategy Games
*   **2.7** FPS (First Person Shooters)
*   **2.8** Gaming Hardware & Setup
*   **2.9** Game Lore, Theories & Easter Eggs

### 3. Technology & Science
*   **3.1** Consumer Tech Reviews (Phones, Laptops)
*   **3.2** PC Building & Hardware Components
*   **3.3** Programming, Coding & Software Development
*   **3.4** Artificial Intelligence & Machine Learning
*   **3.5** Cybersecurity & Hacking
*   **3.6** Space, Astronomy & Astrophysics
*   **3.7** Engineering & Robotics
*   **3.8** Physics & Mathematics
*   **3.9** Biology & Nature Documentaries

### 4. Education & Knowledge
*   **4.1** History & Historical Documentaries
*   **4.2** Language Learning & Linguistics
*   **4.3** Philosophy & Psychology
*   **4.4** Law & Legal Education
*   **4.5** Geography & Cartography
*   **4.6** Video Essays & Cultural Analysis
*   **4.7** How-To & Tutorials (General)
*   **4.8** True Crime & Mysteries

### 5. Lifestyle, Health & Fitness
*   **5.1** Gym Workouts & Bodybuilding
*   **5.2** Yoga, Meditation & Mental Health
*   **5.3** Nutrition, Diet & Supplements
*   **5.4** Men's Fashion & Grooming
*   **5.5** Women's Fashion & Style
*   **5.6** Makeup, Beauty & Skincare
*   **5.7** Travel Vlogs & Digital Nomad Life
*   **5.8** Family, Parenting & Baby Care
*   **5.9** Minimalism & Organization

### 6. Entertainment, Comedy & Pop Culture
*   **6.1** Comedy Skits & Parodies
*   **6.2** Stand-up Comedy
*   **6.3** Movie & TV Show Reviews
*   **6.4** Celebrity News, Gossip & Drama
*   **6.5** Reaction Videos
*   **6.6** Pranks, Challenges & Social Experiments
*   **6.7** ASMR & Relaxation
*   **6.8** Magic & Illusions
*   **6.9** Anime & Manga Culture

### 7. Food, Home & DIY
*   **7.1** Cooking Recipes & Culinary Techniques
*   **7.2** Street Food & Food Reviews
*   **7.3** Baking & Desserts
*   **7.4** Home Renovation & Interior Design
*   **7.5** Woodworking & Metalworking
*   **7.6** Gardening & Plant Care
*   **7.7** Van Life, Tiny Homes & Off-Grid Living
*   **7.8** Arts, Crafts & Painting
*   **7.9** Pets & Animal Training

### 8. Sports & Automotive
*   **8.1** Football (Soccer) Highlights & Analysis
*   **8.2** Basketball (NBA) & American Sports
*   **8.3** Combat Sports (MMA, Boxing, UFC)
*   **8.4** Formula 1 & Motorsport Racing
*   **8.5** Car Reviews & Supercars
*   **8.6** Car Mechanics, Restoration & Mods
*   **8.7** Motorcycles & Biking
*   **8.8** Skateboarding, Surfing & Extreme Sports

### 9. Music & Audio
*   **9.1** Official Music Videos
*   **9.2** Live Performances & Concerts
*   **9.3** Music Production & Beat Making
*   **9.4** Instrument Tutorials (Guitar, Piano)
*   **9.5** DJ Sets & Electronic Music
*   **9.6** Lo-Fi & Study Music
*   **9.7** Classical & Instrumental
*   **9.8** Rap & Hip-Hop Culture

### 10. News, Politics & Society
*   **10.1** Daily News & Current Events
*   **10.2** Political Commentary & Debate
*   **10.3** Social Commentary & Criticism
*   **10.4** Religion, Spirituality & Theology
*   **10.5** LGBTQ+ Issues & Culture
*   **10.6** Environmentalism & Climate Change

---

### Tip for using this with XLM-RoBERTa

When using a Zero-Shot classification pipeline, you can use these strings directly.

For the video you provided (`"Montando uma carteira de dividendos"`), XLM-RoBERTa will likely output:

1.  **1.2 Investing & Stock Market** (High Probability)
2.  **1.1 Personal Finance & Budgeting** (Medium Probability)
3.  **10.1 Daily News** (Low Probability)
4.  **6.1 Comedy Skits** (Zero Probability)