-- Drop table if exists
DROP TABLE IF EXISTS tasks;

-- Create tasks table
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on status for faster filtering
CREATE INDEX idx_tasks_status ON tasks(status);

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger to automatically update updated_at
CREATE TRIGGER update_tasks_updated_at 
    BEFORE UPDATE ON tasks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Insert sample data
INSERT INTO tasks (title, description, status) VALUES
    ('Complete project documentation', 'Write comprehensive documentation for the task manager API', 'pending'),
    ('Review pull requests', 'Review and merge pending pull requests from team members', 'in_progress'),
    ('Setup CI/CD pipeline', 'Configure GitHub Actions for automated testing and deployment', 'pending'),
    ('Fix authentication bug', 'Resolve issue with JWT token expiration', 'completed'),
    ('Update dependencies', 'Update all npm packages to latest stable versions', 'pending');

-- Verify data
SELECT * FROM tasks ORDER BY id;