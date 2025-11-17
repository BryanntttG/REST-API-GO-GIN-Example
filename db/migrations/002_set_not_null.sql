ALTER TABLE events 
    ALTER COLUMN user_id SET NOT NULL;

ALTER TABLE registrations 
    ALTER COLUMN user_id SET NOT NULL;

ALTER TABLE registrations 
    ALTER COLUMN event_id SET NOT NULL;
