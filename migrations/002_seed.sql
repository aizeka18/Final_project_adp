DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM users WHERE id=1) THEN
    INSERT INTO pets (owner_id, name, breed, age_months, price, status, image_url)
    VALUES
      (1, 'Luna', 'Golden Retriever', 10, 220000, 'Available', 'https://images.unsplash.com/photo-1552053831-71594a27632d?auto=format&fit=crop&w=1200&q=70'),
      (1, 'Milo', 'British Shorthair', 14, 180000, 'Available', 'https://images.unsplash.com/photo-1518791841217-8f162f1e1131?auto=format&fit=crop&w=1200&q=70'),
      (1, 'Kira', 'Corgi', 8, 200000, 'Adopted', 'https://images.unsplash.com/photo-1557970876-77d88b0d0ec0?auto=format&fit=crop&w=1200&q=70'),
      (1, 'Rocky', 'Husky', 12, 240000, 'Available', 'https://images.unsplash.com/photo-1517849845537-4d257902454a?auto=format&fit=crop&w=1200&q=70')
    ON CONFLICT DO NOTHING;

    INSERT INTO products (owner_id, name, category, price, stock, image_url)
    VALUES
      (1, 'Premium Dry Food', 'Food', 19000, 120, 'https://images.unsplash.com/photo-1615486364056-6b20b3b2d9d8?auto=format&fit=crop&w=1200&q=70'),
      (1, 'Soft Bed Deluxe', 'Accessories', 35000, 40, 'https://images.unsplash.com/photo-1583337130417-3346a1be7dee?auto=format&fit=crop&w=1200&q=70'),
      (1, 'Smart Collar', 'Gadgets', 42000, 25, 'https://images.unsplash.com/photo-1625580910060-72e8f691b3be?auto=format&fit=crop&w=1200&q=70'),
      (1, 'Eco Toy Set', 'Toys', 12000, 200, 'https://images.unsplash.com/photo-1583511655936-0c49f361b0b1?auto=format&fit=crop&w=1200&q=70')
    ON CONFLICT DO NOTHING;
  END IF;
END $$;
