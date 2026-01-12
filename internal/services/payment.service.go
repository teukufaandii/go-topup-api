package services

import (
	"context"
	"errors"
	"topup-api/internal/dto/response"
	"topup-api/internal/models"
	"topup-api/internal/repository"
)

type PaymentService interface {
	GetPaymentChannels(ctx context.Context) ([]response.PaymentChannelResponse, error)
	GetPaymentChannelByCode(ctx context.Context, code string) (*response.PaymentChannelResponse, error)
	GetChannelsByType(ctx context.Context, paymentType string) ([]response.PaymentChannelResponse, error)
	GetChannelsGroup(ctx context.Context) ([]response.PaymentChannelGroupResponse, error)
	CalculateFee(ctx context.Context, channelCode string, amount float64) (*response.FeeCalculationResponse, error)
}

type paymentService struct {
	channelRepo repository.PaymentChannelRepository
}

func NewPaymentService(channelRepo repository.PaymentChannelRepository) PaymentService {
	return &paymentService{
		channelRepo: channelRepo,
	}
}

func (s *paymentService) GetPaymentChannels(ctx context.Context) ([]response.PaymentChannelResponse, error) {
	channels, err := s.channelRepo.FindAllActive(ctx)
	if err != nil {
		return nil, errors.New("failed to fetch payment channels")
	}

	var responses []response.PaymentChannelResponse
	for _, channel := range channels {
		responses = append(responses, *response.ToPaymentChannelResponse(&channel))
	}

	return responses, nil
}

func (s *paymentService) GetPaymentChannelByCode(ctx context.Context, code string) (*response.PaymentChannelResponse, error) {
	channel, err := s.channelRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, errors.New("payment channel not found")
	}

	if channel.Status != models.ChannelStatusActive {
		return nil, errors.New("payment channel is not available")
	}

	return response.ToPaymentChannelResponse(channel), nil
}

func (s *paymentService) GetChannelsByType(ctx context.Context, paymentType string) ([]response.PaymentChannelResponse, error) {
	channels, err := s.channelRepo.FindByType(ctx, paymentType)
	if err != nil {
		return nil, errors.New("failed to fetch payment channels")
	}

	var responses []response.PaymentChannelResponse
	for _, channel := range channels {
		if channel.Status == models.ChannelStatusActive {
			responses = append(responses, *response.ToPaymentChannelResponse(&channel))
		}
	}

	return responses, nil
}

func (s *paymentService) GetChannelsGroup(ctx context.Context) ([]response.PaymentChannelGroupResponse, error) {
	channels, err := s.channelRepo.FindAllActive(ctx)
	if err != nil {
		return nil, errors.New("failed to fetch payment channels")
	}

	// Group by type
	groups := make(map[string][]response.PaymentChannelResponse)
	for _, channel := range channels {
		channelType := string(channel.Type)
		groups[channelType] = append(groups[channelType], *response.ToPaymentChannelResponse(&channel))
	}

	var result []response.PaymentChannelGroupResponse
	for channelType, channelList := range groups {
		result = append(result, response.PaymentChannelGroupResponse{
			Type:     channelType,
			Channels: channelList,
		})
	}

	return result, nil

}

func (s *paymentService) CalculateFee(ctx context.Context, channelCode string, amount float64) (*response.FeeCalculationResponse, error) {
	channel, err := s.channelRepo.FindByCode(ctx, channelCode)
	if err != nil {
		return nil, errors.New("payment channel not found")
	}

	feeAmount := channel.CalculateFee(amount)
	totalAmount := amount + feeAmount

	return &response.FeeCalculationResponse{
		Amount:      amount,
		FeePercent:  channel.FeePercent,
		FeeFlat:     channel.FeeFlat,
		FeeAmount:   feeAmount,
		TotalAmount: totalAmount,
	}, nil
}
