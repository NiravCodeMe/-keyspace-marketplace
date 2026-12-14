INSERT OR IGNORE INTO products VALUES
(1,'Neon Frontier','Steam','GLOBAL','Explore a sprawling cyberpunk city, uncover hidden factions and rewrite the future. Single-player action RPG.','neon',5999,95),
(2,'Ashes of the North','Steam','EUROPE','Survive the frozen wilds and forge your own legend in a dark fantasy adventure.','ashes',4999,99),
(3,'Velocity Horizon','Xbox','GLOBAL','Race across coastal highways and mountain roads in an open-world racing experience.','velocity',6999,87),
(4,'Orbital Divide','Steam','GLOBAL','Command a fleet, explore distant systems and defend your colony in deep space.','orbital',3999,82),
(5,'Wildwood Chronicles','Nintendo','EUROPE','Discover a cozy forest village, grow crops and befriend its curious inhabitants.','wildwood',2999,76),
(6,'Shadow Protocol','Steam','GLOBAL','Infiltrate enemy facilities in a tactical stealth adventure.','shadow',4999,92),
(7,'Rift Runners','Xbox','EUROPE','Team up with friends and fight through procedurally generated dimensions.','rift',3499,73),
(8,'Kingdom of Embers','Steam','GLOBAL','Build a kingdom and lead armies through a sweeping medieval strategy campaign.','kingdom',5999,88),
(9,'Ocean Echoes','Nintendo','GLOBAL','Dive into mysterious underwater ruins and discover the secrets of an ancient ocean.','ocean',2499,65),
(10,'Solar Strike','PlayStation','EUROPE','Fast-paced arcade combat across a collapsing solar system.','solar',3999,79),
(11,'Pixel Valley','Steam','GLOBAL','A relaxing pixel-art farming and crafting adventure.','pixel',1999,85),
(12,'Night Circuit','PlayStation','GLOBAL','Master nighttime street racing and build your dream garage.','night',4999,81);
INSERT OR IGNORE INTO sellers VALUES (1,'GameVault','99.8'),(2,'Digital Galaxy','99.2'),(3,'KeyForge','98.7');
INSERT OR IGNORE INTO offers(id,product_id,seller_id,price_cents,stock) SELECT id*10+1,id,1,retail_cents*43/100,20 FROM products;
INSERT OR IGNORE INTO offers(id,product_id,seller_id,price_cents,stock) SELECT id*10+2,id,2,retail_cents*48/100,15 FROM products;
INSERT OR IGNORE INTO offers(id,product_id,seller_id,price_cents,stock) SELECT id*10+3,id,3,retail_cents*51/100,10 FROM products;
INSERT OR IGNORE INTO homepage_blocks VALUES (1,'hero','Your next adventure starts here','Discover digital games. Compare trusted demo sellers. Play for less.','Explore deals','DIGITAL GAME MARKETPLACE',1),(2,'bestsellers','Trending games','The community’s most popular picks','View all','',2),(3,'deals','Deals worth grabbing','More games. Less spending.','View all','',3),(4,'benefits','','','','',4);

INSERT OR IGNORE INTO homepage_benefits VALUES (1,'Instant demo key delivery','bolt'),(2,'Compare sellers safely','shield'),(3,'Global digital marketplace','globe');
