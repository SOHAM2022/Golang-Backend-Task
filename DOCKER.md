# Docker Quick Reference

## 🚀 Start the Application

```bash
docker-compose up -d
```

## 📊 Check Status

```bash
docker-compose ps
```

## 📝 View Logs

```bash
# View all logs
docker-compose logs

# Follow logs (real-time)
docker-compose logs -f

# View specific service logs
docker-compose logs app
docker-compose logs postgres
```

## 🔄 Restart Services

```bash
docker-compose restart
```

## 🛑 Stop Services

```bash
docker-compose down
```

## 🗑️ Remove Everything (including data)

```bash
docker-compose down -v
```

## 🔨 Rebuild After Code Changes

```bash
docker-compose up -d --build
```

## 🐚 Execute Commands in Container

```bash
# Access app container shell
docker-compose exec app sh

# Access postgres container
docker-compose exec postgres psql -U postgres -d userdb
```

## 🧪 Quick Test

```bash
# Health check
curl http://localhost:3000/health

# Create user
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Test User","dob":"1990-01-01"}'

# Get user
curl http://localhost:3000/api/v1/users/1
```

## 🔍 Troubleshooting

### Port Already in Use

If port 3000 is in use, edit `docker-compose.yml`:
```yaml
ports:
  - "8080:3000"  # Change 3000 to 8080 or any available port
```

### Database Connection Issues

Check if PostgreSQL container is healthy:
```bash
docker-compose ps
```

View database logs:
```bash
docker-compose logs postgres
```

### Application Not Starting

Check application logs:
```bash
docker-compose logs app
```

Rebuild from scratch:
```bash
docker-compose down -v
docker-compose up -d --build
```
