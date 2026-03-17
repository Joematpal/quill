# Content Types Metadata Analysis

## Unique Metadata Patterns

Looking at all the content types I mentioned, here are the **distinct metadata structures** needed:

### **1. Base Content** (5 types)
**Shared fields**: `title`, `description`, `date`, `author`, `tags[]`
- `post`, `page`, `doc`, `tutorial`, `note`

### **2. Professional** (4 unique patterns)
- **`resume`**: `position`, `company`, `start_date`, `end_date`, `skills[]`, `achievements[]`
- **`service`**: `price`, `duration`, `features[]`, `testimonials[]`  
- **`testimonial`**: `client_name`, `client_company`, `rating`, `project_type`
- **`case-study`**: `client`, `challenge`, `solution`, `results`, `tech_stack[]`

### **3. Media** (6 unique patterns)
- **`gallery`**: `images[]`, `location`, `camera_settings`, `date_taken`
- **`video`**: `video_url`, `duration`, `transcript`, `chapters[]`, `quality`
- **`podcast`**: `audio_url`, `duration`, `guests[]`, `episode_number`, `transcript`
- **`snippet`**: `language`, `framework`, `complexity`, `use_case`, `github_gist`
- **`book`**: `isbn`, `author`, `rating`, `genre`, `publication_date`, `pages`
- **`artwork`**: `medium`, `dimensions`, `year_created`, `gallery`, `price`, `available`

### **4. Personal/Lifestyle** (3 unique patterns)
- **`journal`**: `mood`, `weather`, `location`, `private`, `tags[]`
- **`recipe`**: `ingredients[]`, `prep_time`, `cook_time`, `servings`, `difficulty`, `cuisine`
- **`travel`**: `coordinates`, `trip_duration`, `budget`, `companions`, `highlights[]`

### **5. Events/Community** (4 unique patterns)  
- **`event`**: `date`, `time`, `location`, `speakers[]`, `registration_url`, `price`
- **`announcement`**: `priority`, `category`, `expires_on`, `target_audience`
- **`newsletter`**: `issue_number`, `publish_date`, `subscriber_count`, `topics[]`
- **`changelog`**: `version`, `release_date`, `breaking_changes[]`, `features[]`, `bug_fixes[]`

### **6. Academic** (3 unique patterns)
- **`course`**: `lessons[]`, `duration`, `difficulty`, `prerequisites[]`, `certificate`
- **`research`**: `doi`, `journal`, `co_authors[]`, `keywords[]`, `citation_count`
- **`quiz`**: `questions[]`, `time_limit`, `passing_score`, `category`

### **7. E-commerce** (2 unique patterns)
- **`product`**: `price`, `sku`, `category`, `inventory`, `specifications`, `images[]`
- **`review`**: `rating`, `pros[]`, `cons[]`, `recommendation`, `verified_purchase`

### **8. Creative** (2 unique patterns)
- **`story`**: `genre`, `word_count`, `characters[]`, `setting`, `series`
- **`music`**: `artist`, `album`, `genre`, `duration`, `spotify_url`, `lyrics`

## Summary

**Total Content Types Listed**: ~29 types
**Unique Metadata Patterns**: ~25 distinct structures
**Shared Base Pattern**: ~5 types use basic content metadata

Most content types need their own unique metadata structure, making the extensible design very valuable!