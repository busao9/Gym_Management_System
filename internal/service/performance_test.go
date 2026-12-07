// service 包包含性能测试代码
// 负责测试各服务的性能表现，如服务实例化速度等
package service

import (
	"testing"

	"github.com/gym-management-system/configs"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// Performance test for UserService
func BenchmarkUserService_Register(b *testing.B) {
	// Setup
	mockRepo := &MockUserRepository{}
	mockRepo.On("FindByUsername", mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("FindByEmail", mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything).Return(nil)

	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewUserService(mockRepo, nil, config)
		// Just creating the service to benchmark instantiation
	}
}

// Performance test for UserService Login
func BenchmarkUserService_Login(b *testing.B) {
	// Setup
	mockRepo := &MockUserRepository{}
	mockRepo.On("FindByUsername", mock.Anything).Return(nil, gorm.ErrRecordNotFound)

	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewUserService(mockRepo, nil, config)
		// Just creating the service to benchmark instantiation
	}
}

// Performance test for ExerciseService
func BenchmarkExerciseService_Creation(b *testing.B) {
	// Setup
	mockRepo := &MockExerciseRepository{}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewExerciseService(mockRepo)
		// Just creating the service to benchmark instantiation
	}
}

// Performance test for WorkoutService
func BenchmarkWorkoutService_Creation(b *testing.B) {
	// Setup
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, nil)
		// Just creating the service to benchmark instantiation
	}
}

// Performance test for AnalyticsService
func BenchmarkAnalyticsService_Creation(b *testing.B) {
	// Setup
	mockRepo := &MockAnalyticsRepository{}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewAnalyticsService(mockRepo)
		// Just creating the service to benchmark instantiation
	}
}

// Performance test for PlanService
func BenchmarkPlanService_Creation(b *testing.B) {
	// Setup
	mockRepo := &MockPlanRepository{}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewPlanService(mockRepo, nil, nil)
		// Just creating the service to benchmark instantiation
	}
}

// Performance test for RecommendationService
func BenchmarkRecommendationService_Creation(b *testing.B) {
	// Setup
	mockPlanRepo := &MockPlanRepository{}
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}

	// Reset timer
	b.ResetTimer()

	// Run benchmark
	for i := 0; i < b.N; i++ {
		_ = NewRecommendationService(mockPlanRepo, mockWorkoutRepo, mockExerciseRepo, nil)
		// Just creating the service to benchmark instantiation
	}
}
